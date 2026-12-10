package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"gravityquota/internal/history"
)

// TestSyntheticCapacity uses only TempDir. SQL bulk loading measures capacity,
// not production collector throughput; every fixture is tagged synthetic.
func TestSyntheticCapacity(t *testing.T) {
	if os.Getenv("GQ_ANALYTICS_SCALE") != "1" {
		t.Skip("set GQ_ANALYTICS_SCALE=1 for 10k/100k/1M/5M temporary synthetic samples")
	}
	for _, size := range []int{10000, 100000, 1000000, 5000000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "synthetic-history.db")
			s, err := history.Open(ctx, path, history.Options{AllowSynthetic: true})
			if err != nil {
				t.Fatal(err)
			}
			_ = s.Close()
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
			start := time.Now()
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			for _, query := range []string{
				"CREATE TEMP TABLE seq(i INTEGER PRIMARY KEY)",
				fmt.Sprintf("INSERT INTO seq WITH RECURSIVE n(i) AS(SELECT 0 UNION ALL SELECT i+1 FROM n WHERE i+1<%d) SELECT i FROM n", size/20),
				fmt.Sprintf("INSERT INTO profiles SELECT printf('p%%d',i),'synthetic profile '||i,%d,0 FROM seq WHERE i<100", base.UnixNano()),
				"INSERT INTO series(id,profile_id,generation,group_key,bucket_key,group_name,bucket_name,window) SELECT p.i*20+b.i+1,printf('p%d',p.i),'gen',printf('%064x',1),printf('%064x',b.i+1),'Models','Bucket '||b.i,'same' FROM seq p CROSS JOIN seq b WHERE p.i<100 AND b.i<20",
				fmt.Sprintf("INSERT INTO observations(id,uid,profile_id,generation,observed_at,provider_version,source,validation,schema_version) SELECT i+1,'synthetic_'||i,printf('p%%d',i%%100),'gen',%d+(i/100)*60000000000,'synthetic','synthetic','validated',1 FROM seq", base.UnixNano()),
				"INSERT INTO samples SELECT o.id,s.id,o.observed_at,0.9-(o.id/100%1000)*0.0001,NULL,NULL,0,0 FROM observations o JOIN series s ON s.profile_id=o.profile_id",
			} {
				if _, err := tx.ExecContext(ctx, query); err != nil {
					t.Fatal(err)
				}
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			load := time.Since(start)
			t.Logf("synthetic load complete: %d samples in %s", size, load)
			_ = db.Close()
			start = time.Now()
			openCtx, cancelOpen := context.WithTimeout(ctx, 3*time.Second)
			s, err = history.Open(openCtx, path, history.Options{AllowSynthetic: true})
			cancelOpen()
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			open := time.Since(start)
			start = time.Now()
			stats, err := s.Stats(ctx)
			if err != nil || stats.Samples != int64(size) {
				t.Fatalf("capacity counts: %+v %v", stats, err)
			}
			statsTime := time.Since(start)
			until := base.Add(time.Duration(size/20/100+1) * time.Minute)
			filter := history.Filter{ProfileID: "p0", GroupID: fmt.Sprintf("%064x", 1), BucketID: fmt.Sprintf("%064x", 1), From: base, Until: until}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start = time.Now()
			r, err := Analyze(ctx, s, filter, Options{Now: until})
			if err != nil || r.Summary.Count == 0 {
				t.Fatal("capacity analytics", err)
			}
			queryTime := time.Since(start)
			runtime.ReadMemStats(&after)
			start = time.Now()
			if err := history.Export(ctx, s, filter, "csv", io.Discard); err != nil {
				t.Fatal(err)
			}
			exportTime := time.Since(start)
			start = time.Now()
			if _, err := s.Cleanup(ctx, 7, until.Add(8*24*time.Hour)); err != nil {
				t.Fatal(err)
			}
			cleanupTime := time.Since(start)
			if err := s.Check(ctx); err != nil {
				t.Fatal(err)
			}
			t.Logf("SYNTHETIC samples=%d profiles=100 sql_bulk_load=%s open_schema_validation=%s stats=%s analytics=%s export_one_series=%s cleanup=%s db_bytes=%d wal_bytes=%d query_alloc_bytes=%d goroutines=%d", size, load, open, statsTime, queryTime, exportTime, cleanupTime, stats.DatabaseBytes, stats.WALBytes, after.TotalAlloc-before.TotalAlloc, runtime.NumGoroutine())
		})
	}
}
