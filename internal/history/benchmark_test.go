package history

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkHistoryInsert(b *testing.B) {
	for _, profiles := range []int{1, 6, 20, 50, 100, 500} {
		b.Run(fmt.Sprint(profiles), func(b *testing.B) {
			ctx := context.Background()
			s, err := Open(ctx, filepath.Join(b.TempDir(), "synthetic.db"), Options{AllowSynthetic: true})
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			at := time.Now().UTC()
			batch := make([]Observation, 32)
			for i := range batch {
				batch[i] = fixture(at, fmt.Sprint("obs_", i))
				batch[i].ProfileID = fmt.Sprint("profile_", i%profiles)
			}
			iteration := 0
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				for i := range batch {
					batch[i].ID = fmt.Sprintf("obs_%d_%d", iteration, i)
					batch[i].ProfileID = fmt.Sprint("profile_", (iteration*32+i)%profiles)
				}
				if n, err := s.InsertBatch(ctx, batch); err != nil || n != len(batch) {
					b.Fatal(n, err)
				}
				iteration++
			}
			b.ReportMetric(float64(iteration*32)/b.Elapsed().Seconds(), "observations/s")
		})
	}
}
