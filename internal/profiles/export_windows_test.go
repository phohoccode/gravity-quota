package profiles

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportPrivateAtomicAndConfined(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	write := func(w io.Writer) error { _, err := io.WriteString(w, "original"); return err }
	for _, name := range []string{"../outside.csv", `..\outside.csv`, "CON.csv", "com1.json", "NUL.extra.csv", "name.txt", `C:\outside.csv`, "bad.csv:stream"} {
		if _, err := s.ExportFile(ctx, name, false, write); err == nil {
			t.Fatalf("unsafe path %q accepted", name)
		}
	}
	path, err := s.ExportFile(ctx, "report.csv", false, write)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkACL(path, false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportFile(ctx, "report.csv", false, write); err == nil {
		t.Fatal("implicit overwrite")
	}
	failed := func(w io.Writer) error {
		_, _ = io.WriteString(w, "partial")
		return errors.New("simulated export failure")
	}
	if _, err := s.ExportFile(ctx, "report.csv", true, failed); err == nil {
		t.Fatal("failed export succeeded")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatal("failed export changed destination")
	}
	canceled, cancel := context.WithCancel(ctx)
	if _, err := s.ExportFile(canceled, "report.csv", true, func(w io.Writer) error { cancel(); _, err := io.WriteString(w, "canceled"); return err }); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled export committed", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "original" {
		t.Fatal("canceled export changed destination")
	}
	if _, err := s.ExportFile(ctx, path, true, func(w io.Writer) error { _, err := io.WriteString(w, "complete"); return err }); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".history-export-") {
			t.Fatal("temporary export leaked")
		}
	}
}
