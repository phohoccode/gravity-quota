package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestPrivateStoreAndCrossProcessLock(t *testing.T) {
	parent := t.TempDir()
	if _, err := Open(parent); err == nil {
		t.Fatal("an existing directory without a protected ACL was accepted")
	}
	store, err := Open(filepath.Join(parent, "managed"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(ctx, "alpha"); err == nil {
		t.Fatal("an existing profile was overwritten")
	}
	if err := store.Add(ctx, "../alpha"); err == nil {
		t.Fatal("a traversal profile name was accepted")
	}
	err = store.With(ctx, "alpha", func(p Profile) error {
		if _, err := p.CheckSession(); err != nil {
			return err
		}
		if err := p.Save(State{Binding: "example-test-binding"}); err != nil {
			return err
		}
		if err := p.Save(State{Binding: "updated-test-binding"}); err != nil {
			return err
		}
		state, err := p.Load()
		if err != nil || state.Binding != "updated-test-binding" {
			t.Fatalf("state did not survive atomic replacement: %v", err)
		}
		otherCtx, cancel := context.WithTimeout(ctx, 180*time.Millisecond)
		defer cancel()
		err = store.With(otherCtx, "alpha", func(Profile) error {
			t.Fatal("a second Windows lock handle was granted the same profile")
			return nil
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected lock timeout, got %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Remove(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store.Root, "p-alpha")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("removed profile still exists: %v", err)
	}
}

func TestSessionRejectsHardLinksAndOpenACL(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	svc := Service{Store: store, Client: &testClient{identity: "mock-account"}, Timeout: time.Second}
	addTestSession(t, svc, "alpha")
	if err := svc.With(ctx, "alpha", func(p Profile) error {
		link := filepath.Join(p.Path, "hard-link-fixture")
		if err := os.Link(p.sessionPath(), link); err != nil {
			return err
		}
		if _, err := p.CheckSession(); err == nil {
			t.Fatal("hard-linked session was accepted")
		}
		if err := os.Remove(link); err != nil {
			return err
		}
		sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;WD)")
		if err != nil {
			return err
		}
		dacl, _, err := sd.DACL()
		if err != nil {
			return err
		}
		if err := windows.SetNamedSecurityInfo(p.sessionPath(), windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
			return err
		}
		if _, err := p.CheckSession(); err == nil {
			t.Fatal("session with an ACL granting access to Everyone was accepted")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
