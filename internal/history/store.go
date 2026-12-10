package history

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Options struct {
	Guard          func() error // Validates the application-owned directory, db and SQLite sidecars.
	AllowSynthetic bool
}
type Store struct {
	db      *sql.DB
	path    string
	options Options
	writes  sync.Mutex
	epoch   int64
}

func Open(ctx context.Context, path string, options Options) (*Store, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("history database path must be absolute")
	}
	if options.Guard != nil {
		if err := options.Guard(); err != nil {
			return nil, err
		}
	}
	uri := filepath.ToSlash(path)
	if !strings.HasPrefix(uri, "/") {
		uri = "/" + uri
	}
	u := url.URL{Scheme: "file", Path: uri}
	q := url.Values{}
	// Reserve the SQLite writer before acquiring any profile lease. Busy waits
	// must never hold up a Live refresh on the same profile.
	q.Set("_txlock", "immediate")
	for _, pragma := range []string{"busy_timeout=2000", "foreign_keys=ON", "synchronous=FULL", "trusted_schema=OFF", "cache_size=-8192"} {
		q.Add("_pragma", pragma)
	}
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	s := &Store{db: db, path: path, options: options}
	fail := func(err error) (*Store, error) { _ = db.Close(); return nil, err }
	if err := db.PingContext(ctx); err != nil {
		return fail(err)
	}
	// Opening validates the schema through migrate and metadata queries. A full
	// page scan exceeded the collector's 3s deadline at 5M synthetic samples;
	// integrity_check is explicit maintenance, never a per-session startup scan.
	if err := s.migrate(ctx); err != nil {
		return fail(err)
	}
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&journal); err != nil || journal != "wal" {
		return fail(errors.Join(errors.New("history requires WAL mode"), err))
	}
	if _, err := db.ExecContext(ctx, "PRAGMA wal_autocheckpoint=1000; PRAGMA journal_size_limit=16777216"); err != nil {
		return fail(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT value FROM metadata WHERE key='privacy_epoch'").Scan(&s.epoch); err != nil {
		return fail(err)
	}
	if options.Guard != nil {
		if err := options.Guard(); err != nil {
			return fail(err)
		}
	}
	return s, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > SchemaVersion {
		return errors.New("history database was created by a newer GravityQuota; it has not been changed")
	}
	if version == 0 {
		if _, err := tx.ExecContext(ctx, schema); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const schema = `
CREATE TABLE metadata(key TEXT PRIMARY KEY,value INTEGER NOT NULL);
INSERT INTO metadata VALUES('privacy_epoch',0);
CREATE TABLE profiles(id TEXT PRIMARY KEY,name TEXT NOT NULL,created_at INTEGER NOT NULL,archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN(0,1)));
CREATE TABLE observations(id INTEGER PRIMARY KEY,uid TEXT NOT NULL UNIQUE,profile_id TEXT NOT NULL REFERENCES profiles(id),generation TEXT NOT NULL,observed_at INTEGER NOT NULL,provider_version TEXT NOT NULL,source TEXT NOT NULL CHECK(source IN('live','synthetic')),validation TEXT NOT NULL CHECK(validation='validated'),schema_version INTEGER NOT NULL CHECK(schema_version=1));
CREATE INDEX observations_profile_time ON observations(profile_id,observed_at,id);
CREATE INDEX observations_time ON observations(observed_at,id);
CREATE TABLE series(id INTEGER PRIMARY KEY,profile_id TEXT NOT NULL REFERENCES profiles(id),generation TEXT NOT NULL,group_key TEXT NOT NULL,bucket_key TEXT NOT NULL,group_name TEXT NOT NULL,bucket_name TEXT NOT NULL,window TEXT NOT NULL,UNIQUE(profile_id,generation,group_key,bucket_key,group_name,bucket_name,window));
CREATE INDEX series_lookup ON series(profile_id,group_key,bucket_key);
CREATE TABLE samples(observation_id INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,series_id INTEGER NOT NULL REFERENCES series(id),observed_at INTEGER NOT NULL,fraction REAL CHECK(fraction IS NULL OR (fraction>=0 AND fraction<=1)),remaining_count INTEGER CHECK(remaining_count IS NULL OR remaining_count>=0),reset_at INTEGER,disabled INTEGER NOT NULL CHECK(disabled IN(0,1)),exhausted INTEGER NOT NULL CHECK(exhausted IN(0,1)),PRIMARY KEY(observation_id,series_id));
CREATE INDEX samples_series_time ON samples(series_id,observed_at,observation_id);
CREATE TABLE clear_marks(profile_id TEXT PRIMARY KEY,cutoff_at INTEGER NOT NULL);
PRAGMA user_version=1;
`

func (s *Store) guard() error {
	if s.options.Guard != nil {
		return s.options.Guard()
	}
	return nil
}

// InsertBatch is bounded by callers and commits complete observations atomically.
// Production collectors additionally hold a current-profile lease around this call.
func (s *Store) InsertBatch(ctx context.Context, observations []Observation) (int, error) {
	return s.insertBatch(ctx, observations, nil)
}

// insertBatch reserves the database writer before entering the current-profile
// lease. The lease must invoke persist synchronously and keep its lock until it
// returns; persist commits the transaction before releasing the identity fence.
func (s *Store) insertBatch(ctx context.Context, observations []Observation, current func(context.Context, Observation, func(Observation) error) error) (int, error) {
	if len(observations) > 256 {
		return 0, errors.New("history batch exceeds 256 observations")
	}
	for _, o := range observations {
		if err := o.Validate(s.options.AllowSynthetic); err != nil {
			return 0, err
		}
	}
	if err := s.guard(); err != nil {
		return 0, err
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var epoch int64
	if err := tx.QueryRowContext(ctx, "SELECT value FROM metadata WHERE key='privacy_epoch'").Scan(&epoch); err != nil {
		return 0, err
	}
	if epoch != s.epoch {
		s.epoch = epoch
		return 0, ErrCleared
	}
	written := 0
	persist := func(observations []Observation) error {
		sampleStmt, err := tx.PrepareContext(ctx, "INSERT INTO samples(observation_id,series_id,observed_at,fraction,remaining_count,reset_at,disabled,exhausted) VALUES(?,?,?,?,?,?,?,?)")
		if err != nil {
			return err
		}
		defer sampleStmt.Close()
		for _, o := range observations {
			var cutoff int64
			err := tx.QueryRowContext(ctx, "SELECT cutoff_at FROM clear_marks WHERE profile_id=? OR profile_id='*' ORDER BY cutoff_at DESC LIMIT 1", o.ProfileID).Scan(&cutoff)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if cutoff != 0 && o.At.UnixNano() <= cutoff {
				continue
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO profiles(id,name,created_at) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name WHERE profiles.archived=0", o.ProfileID, o.ProfileName, o.At.UnixNano())
			if err != nil {
				return err
			}
			var archived bool
			if err := tx.QueryRowContext(ctx, "SELECT archived FROM profiles WHERE id=?", o.ProfileID).Scan(&archived); err != nil {
				return err
			}
			if archived {
				continue
			}
			result, err := tx.ExecContext(ctx, "INSERT INTO observations(uid,profile_id,generation,observed_at,provider_version,source,validation,schema_version) VALUES(?,?,?,?,?,?,'validated',1) ON CONFLICT(uid) DO NOTHING", o.ID, o.ProfileID, o.Generation, o.At.UnixNano(), o.ProviderVersion, o.Source)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n == 0 {
				continue
			}
			obsID, err := result.LastInsertId()
			if err != nil {
				return err
			}
			for _, sample := range o.Samples {
				_, err := tx.ExecContext(ctx, "INSERT INTO series(profile_id,generation,group_key,bucket_key,group_name,bucket_name,window) VALUES(?,?,?,?,?,?,?) ON CONFLICT DO NOTHING", o.ProfileID, o.Generation, sample.GroupID, sample.BucketID, sample.Group, sample.Bucket, sample.Window)
				if err != nil {
					return err
				}
				var seriesID int64
				if err := tx.QueryRowContext(ctx, "SELECT id FROM series WHERE profile_id=? AND generation=? AND group_key=? AND bucket_key=? AND group_name=? AND bucket_name=? AND window=?", o.ProfileID, o.Generation, sample.GroupID, sample.BucketID, sample.Group, sample.Bucket, sample.Window).Scan(&seriesID); err != nil {
					return err
				}
				var reset any
				if sample.Reset != nil {
					reset = sample.Reset.UnixNano()
				}
				if _, err := sampleStmt.ExecContext(ctx, obsID, seriesID, o.At.UnixNano(), sample.Fraction, sample.Count, reset, sample.Disabled, sample.Exhausted); err != nil {
					return err
				}
			}
			written++
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return nil
	}
	if current == nil {
		err = persist(observations)
	} else {
		if len(observations) != 1 {
			return 0, errors.New("profile lease requires one observation")
		}
		err = current(ctx, observations[0], func(o Observation) error {
			if err := o.Validate(s.options.AllowSynthetic); err != nil {
				return err
			}
			return persist([]Observation{o})
		})
	}
	if err != nil {
		return 0, err
	}
	return written, nil
}

func (s *Store) Walk(ctx context.Context, filter Filter, visit func(Point) error) error {
	return s.walk(ctx, filter, 0, visit)
}
func (s *Store) WalkExport(ctx context.Context, filter Filter, visit func(Point) error) error {
	return s.walk(ctx, filter, 5000000, visit)
}
func (s *Store) walk(ctx context.Context, filter Filter, forcedLimit int, visit func(Point) error) error {
	if err := filter.Validate(); err != nil {
		return err
	}
	if err := s.guard(); err != nil {
		return err
	}
	limit := filter.Limit
	if limit == 0 {
		limit = MaxQueryRows
	}
	if forcedLimit > 0 {
		limit = forcedLimit
	}
	query := `SELECT o.uid,p.id,p.name,o.generation,o.observed_at,o.source,s.group_key,s.bucket_key,s.group_name,s.bucket_name,s.window,q.fraction,q.remaining_count,q.reset_at,q.disabled,q.exhausted,o.provider_version FROM series s JOIN samples q ON q.series_id=s.id JOIN observations o ON o.id=q.observation_id JOIN profiles p ON p.id=o.profile_id WHERE q.observed_at>=? AND q.observed_at<=?`
	args := []any{filter.From.UnixNano(), filter.Until.UnixNano()}
	for _, part := range []struct{ column, value string }{{"s.profile_id", filter.ProfileID}, {"s.group_key", filter.GroupID}, {"s.bucket_key", filter.BucketID}} {
		if part.value != "" {
			query += " AND " + part.column + "=?"
			args = append(args, part.value)
		}
	}
	query += " ORDER BY q.observed_at,o.id,s.id LIMIT ?"
	args = append(args, limit+1)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		if count > limit {
			return ErrTruncated
		}
		var p Point
		var at int64
		var reset, countValue sql.NullInt64
		var fraction sql.NullFloat64
		if err := rows.Scan(&p.ObservationID, &p.ProfileID, &p.ProfileName, &p.Generation, &at, &p.Source, &p.GroupID, &p.BucketID, &p.Group, &p.Bucket, &p.Window, &fraction, &countValue, &reset, &p.Disabled, &p.Exhausted, &p.ProviderVersion); err != nil {
			return err
		}
		p.At = time.Unix(0, at).UTC()
		if fraction.Valid {
			p.Fraction = &fraction.Float64
		}
		if countValue.Valid {
			p.Count = &countValue.Int64
		}
		if reset.Valid {
			v := time.Unix(0, reset.Int64).UTC()
			p.Reset = &v
		}
		if !validTime(p.At) || (p.Reset != nil && !validTime(*p.Reset)) || (p.Count != nil && *p.Count < 0) || (p.Fraction != nil && (math.IsNaN(*p.Fraction) || math.IsInf(*p.Fraction, 0) || *p.Fraction < 0 || *p.Fraction > 1)) {
			return errors.New("invalid historical record; database preserved")
		}
		if !identifier.MatchString(p.ProfileID) || !identifier.MatchString(p.Generation) || len(p.GroupID) != 64 || len(p.BucketID) != 64 {
			return errors.New("invalid historical identifiers; database preserved")
		}
		if !identifier.MatchString(p.ObservationID) || (p.Source != "live" && p.Source != "synthetic") {
			return ErrInvalidRecord
		}
		if _, err := hex.DecodeString(p.GroupID + p.BucketID); err != nil {
			return ErrInvalidRecord
		}
		p.ProfileName, p.Group, p.Bucket, p.Window = label(p.ProfileName), label(p.Group), label(p.Bucket), label(p.Window)
		p.ProviderVersion = label(p.ProviderVersion)
		if err := visit(p); err != nil {
			return err
		}
	}
	return rows.Err()
}
func (s *Store) Series(ctx context.Context, profileID string) ([]Series, error) {
	if err := s.guard(); err != nil {
		return nil, err
	}
	query := `SELECT DISTINCT p.id,p.name,s.group_key,s.bucket_key,s.group_name,s.bucket_name,s.window,p.archived FROM series s JOIN profiles p ON p.id=s.profile_id`
	args := []any{}
	if profileID != "" {
		query += " WHERE p.id=?"
		args = append(args, profileID)
	}
	query += " ORDER BY p.name,s.group_name,s.bucket_name LIMIT 4097"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Series{}
	for rows.Next() {
		if len(list) >= 4096 {
			return nil, errors.New("too many historical series; filter by profile")
		}
		var v Series
		if err := rows.Scan(&v.ProfileID, &v.ProfileName, &v.GroupID, &v.BucketID, &v.Group, &v.Bucket, &v.Window, &v.Archived); err != nil {
			return nil, err
		}
		if !identifier.MatchString(v.ProfileID) || len(v.GroupID) != 64 || len(v.BucketID) != 64 {
			return nil, ErrInvalidRecord
		}
		if _, err := hex.DecodeString(v.GroupID + v.BucketID); err != nil {
			return nil, ErrInvalidRecord
		}
		v.ProfileName, v.Group, v.Bucket, v.Window = label(v.ProfileName), label(v.Group), label(v.Bucket), label(v.Window)
		list = append(list, v)
	}
	return list, rows.Err()
}
func (s *Store) Stats(ctx context.Context) (Statistics, error) {
	var result Statistics
	result.Profiles = []ProfileStatistics{}
	if err := s.guard(); err != nil {
		return result, err
	}
	var oldest, newest sql.NullInt64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*),MIN(observed_at),MAX(observed_at) FROM observations").Scan(&result.Observations, &oldest, &newest); err != nil {
		return result, err
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM samples").Scan(&result.Samples); err != nil {
		return result, err
	}
	if oldest.Valid {
		v := time.Unix(0, oldest.Int64).UTC()
		result.Oldest = &v
	}
	if newest.Valid {
		v := time.Unix(0, newest.Int64).UTC()
		result.Newest = &v
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.id,p.name,p.archived,COUNT(DISTINCT o.id),COUNT(q.observation_id) FROM profiles p LEFT JOIN observations o ON o.profile_id=p.id LEFT JOIN samples q ON q.observation_id=o.id GROUP BY p.id ORDER BY p.name LIMIT 10001`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(result.Profiles) >= 10000 {
			return result, errors.New("too many history profiles")
		}
		var p ProfileStatistics
		if err := rows.Scan(&p.ID, &p.Name, &p.Archived, &p.Observations, &p.Samples); err != nil {
			return result, err
		}
		if !identifier.MatchString(p.ID) {
			return result, ErrInvalidRecord
		}
		p.Name = label(p.Name)
		result.Profiles = append(result.Profiles, p)
	}
	if f, err := os.Stat(s.path); err == nil {
		result.DatabaseBytes = f.Size()
	}
	if f, err := os.Stat(s.path + "-wal"); err == nil {
		result.WALBytes = f.Size()
	}
	return result, rows.Err()
}

func (s *Store) Clear(ctx context.Context, profileID string, now time.Time) error {
	if err := s.guard(); err != nil {
		return err
	}
	if profileID != "" && !identifier.MatchString(profileID) {
		return errors.New("invalid profile ID")
	}
	if !validTime(now) {
		return errors.New("invalid clear timestamp")
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	mark := profileID
	if mark == "" {
		mark = "*"
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO clear_marks VALUES(?,?) ON CONFLICT(profile_id) DO UPDATE SET cutoff_at=MAX(cutoff_at,excluded.cutoff_at)", mark, now.UnixNano()); err != nil {
		return err
	}
	query := "DELETE FROM observations"
	args := []any{}
	if profileID != "" {
		query += " WHERE profile_id=?"
		args = append(args, profileID)
	}
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM series WHERE NOT EXISTS(SELECT 1 FROM samples WHERE series_id=series.id)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM profiles WHERE archived=0 AND NOT EXISTS(SELECT 1 FROM series WHERE profile_id=profiles.id) AND NOT EXISTS(SELECT 1 FROM observations WHERE profile_id=profiles.id)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE profiles SET name='' WHERE archived=1 AND NOT EXISTS(SELECT 1 FROM observations WHERE profile_id=profiles.id)"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE metadata SET value=value+1 WHERE key='privacy_epoch' AND ?=''", profileID); err != nil {
		return err
	}
	var epoch int64
	if err := tx.QueryRowContext(ctx, "SELECT value FROM metadata WHERE key='privacy_epoch'").Scan(&epoch); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.epoch = epoch
	return nil
}
func (s *Store) Lifecycle(ctx context.Context, id, name string, deleted, retain bool) error {
	if err := s.guard(); err != nil {
		return err
	}
	if !identifier.MatchString(id) {
		return errors.New("invalid history profile")
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if deleted {
		if !retain {
			name = ""
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO profiles(id,name,created_at,archived) VALUES(?,?,?,1) ON CONFLICT(id) DO UPDATE SET archived=1,name=excluded.name", id, label(name), time.Now().UTC().UnixNano()); err != nil {
			return err
		}
		if !retain {
			if _, err := tx.ExecContext(ctx, "DELETE FROM observations WHERE profile_id=?", id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM series WHERE profile_id=?", id); err != nil {
				return err
			}
		}
	} else {
		if _, err := tx.ExecContext(ctx, "UPDATE profiles SET name=? WHERE id=?", label(name), id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Cleanup deletes in bounded transactions; VACUUM is an explicit maintenance action.
func (s *Store) Cleanup(ctx context.Context, days int, now time.Time) (int64, error) {
	if err := s.guard(); err != nil {
		return 0, err
	}
	if err := (Config{RetentionDays: days, DefaultRange: time.Hour}).Validate(); err != nil {
		return 0, err
	}
	if days == 0 {
		return 0, nil
	}
	if !validTime(now) {
		return 0, errors.New("invalid cleanup clock")
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour).UnixNano()
	var total int64
	for batches := 0; batches < 1000; batches++ {
		s.writes.Lock()
		res, err := s.db.ExecContext(ctx, "DELETE FROM observations WHERE id IN(SELECT id FROM observations WHERE observed_at<? ORDER BY observed_at LIMIT 1000)", cutoff)
		s.writes.Unlock()
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
		if n < 1000 {
			// Keep metadata bounded as generations and provider labels change.
			// Tombstones remain to fence deleted profiles; only unused series go.
			for batch := 0; batch < 1000; batch++ {
				s.writes.Lock()
				res, err := s.db.ExecContext(ctx, "DELETE FROM series WHERE id IN(SELECT id FROM series WHERE NOT EXISTS(SELECT 1 FROM samples WHERE series_id=series.id) LIMIT 1000)")
				s.writes.Unlock()
				if err != nil {
					return total, err
				}
				n, err := res.RowsAffected()
				if err != nil {
					return total, err
				}
				if n < 1000 {
					s.writes.Lock()
					_, err := s.db.ExecContext(ctx, "INSERT INTO metadata VALUES('cleanup_clock',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", now.UnixNano())
					s.writes.Unlock()
					return total, err
				}
			}
			return total, errors.New("series cleanup reached safety limit; run maintenance again")
		}
	}
	return total, errors.New("cleanup reached batch safety limit; run maintenance again")
}
func (s *Store) Maintain(ctx context.Context, vacuum bool) error {
	if err := s.guard(); err != nil {
		return err
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	var busy, pages, checkpointed int
	if err := s.db.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &pages, &checkpointed); err != nil {
		return err
	}
	if busy != 0 {
		return errors.New("history checkpoint is busy; close active readers and retry maintenance")
	}
	if vacuum {
		_, err := s.db.ExecContext(ctx, "VACUUM")
		return err
	}
	return nil
}
func (s *Store) Check(ctx context.Context) error {
	if err := s.guard(); err != nil {
		return err
	}
	rows, err := s.db.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			return err
		}
		if result != "ok" {
			return errors.New("history integrity check failed; database preserved")
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return nil
}
func (s *Store) Explain(ctx context.Context, f Filter) (string, error) {
	rows, err := s.db.QueryContext(ctx, "EXPLAIN QUERY PLAN SELECT * FROM samples WHERE series_id=? AND observed_at BETWEEN ? AND ?", 1, f.From.UnixNano(), f.Until.UnixNano())
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var a, c, d int
		var detail string
		if err := rows.Scan(&a, &c, &d, &detail); err != nil {
			return "", err
		}
		fmt.Fprintln(&b, detail)
	}
	return b.String(), rows.Err()
}
