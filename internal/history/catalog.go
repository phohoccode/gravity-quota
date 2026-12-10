package history

import "context"

func (s *Store) ProfileCatalog(ctx context.Context) ([]ProfileStatistics, error) {
	if err := s.guard(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,archived FROM profiles ORDER BY name LIMIT 10001")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ProfileStatistics{}
	for rows.Next() {
		if len(list) >= 10000 {
			return nil, ErrTruncated
		}
		var p ProfileStatistics
		if err := rows.Scan(&p.ID, &p.Name, &p.Archived); err != nil {
			return nil, err
		}
		if !identifier.MatchString(p.ID) {
			return nil, ErrInvalidRecord
		}
		p.Name = label(p.Name)
		list = append(list, p)
	}
	return list, rows.Err()
}
