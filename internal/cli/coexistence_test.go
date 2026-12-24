package cli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tunlite/tunlite/internal/service"
)

func TestRejectUnrelatedAdapterBeforeMutation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := newFakeServiceAdapter(filepath.Join(home, "native"))
	invoke := useFakeServiceAdapter(t, adapter)
	if code, out, stderr := invoke(t, "add", "db", "-D", "1080", "--json", "me@example.com"); code != 0 {
		t.Fatal(out, stderr)
	}
	records, err := serviceRecordStore()
	if err != nil {
		t.Fatal(err)
	}
	record, ok, err := records.Load("db")
	if err != nil || !ok {
		t.Fatal(err)
	}
	record.Adapter = "other-manager"
	if err := records.Write(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"start", "rename"} {
		args := []string{cmd, "db", "--json"}
		if cmd == "rename" {
			args = []string{cmd, "db", "renamed", "--json"}
		}
		if code, out, stderr := invoke(t, args...); code == 0 || len(adapter.startCalls) != 0 {
			t.Fatalf("mismatched adapter accepted for %s: %s %s", cmd, out, stderr)
		}
	}
}

func TestRemovalRechecksDeclarationBeforeNativeMutation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := newFakeServiceAdapter(filepath.Join(home, "native"))
	invoke := useFakeServiceAdapter(t, adapter)
	if code, out, stderr := invoke(t, "add", "db", "-D", "1080", "--json", "me@example.com"); code != 0 {
		t.Fatal(out, stderr)
	}
	config, err := connectionStore(options{})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	// Another client upgraded the file after selection but before lock acquisition.
	if err := os.WriteFile(config.Path(), []byte(`{"configVersion":999,"items":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := stageRemovedConnectionService(context.Background(), doc.Items[0], config.Path(), options{serviceAdapter: func() (service.Adapter, error) { return adapter, nil }})
	if err == nil {
		defer m.finish()
	}
	if err == nil || len(adapter.removeCalls) != 0 {
		t.Fatalf("stale removal reached service: calls=%v err=%v", adapter.removeCalls, err)
	}
}

func TestUnboundNamesRespectFutureRecords(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := newFakeServiceAdapter(filepath.Join(home, "native"))
	invoke := useFakeServiceAdapter(t, adapter)
	if code, out, stderr := invoke(t, "add", "old", "-D", "1080", "--json", "me@example.com"); code != 0 {
		t.Fatal(out, stderr)
	}
	records, err := serviceRecordStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := records.Remove("old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "state", "core", "services", "new.json"), []byte(`{"recordRevision":999}`), 0600); err != nil {
		t.Fatal(err)
	}
	unavailable := options{serviceAdapter: func() (service.Adapter, error) { return nil, os.ErrNotExist }}
	store, err := connectionStore(options{})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	conn := doc.Items[0]
	conn.Metadata.Name = "new"
	if _, err := previewNewConnectionService(t.Context(), conn, store.Path(), unavailable); err == nil {
		t.Error("preview ignored future record without adapter")
	}
	if m, err := stageNewConnectionService(t.Context(), conn, store.Path(), unavailable); err == nil {
		m.finish()
		t.Error("add ignored future record without adapter")
	}
	for _, args := range [][]string{{"rename", "old", "new", "--dry-run"}, {"rename", "old", "new"}} {
		if code, out, stderr := invoke(t, args...); code == 0 {
			t.Errorf("%v accepted future record: %s %s", args, out, stderr)
		}
	}
}

type movingGroupAdapter struct {
	*fakeServiceAdapter
	move func()
}

func (a *movingGroupAdapter) Start(ctx context.Context, ref service.Reference) error {
	if len(a.startCalls) == 0 {
		a.move()
	}
	return a.fakeServiceAdapter.Start(ctx, ref)
}

func TestGroupStartRejectsChangedSelection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := &movingGroupAdapter{fakeServiceAdapter: newFakeServiceAdapter(filepath.Join(home, "native"))}
	invoke := useFakeServiceAdapter(t, adapter)
	for i, name := range []string{"a", "b"} {
		if code, out, stderr := invoke(t, "add", name, "-D", []string{"1080", "1081"}[i], "--group", "work", "me@example.com"); code != 0 {
			t.Fatal(out, stderr)
		}
	}
	adapter.move = func() {
		if code, out, stderr := invoke(t, "set", "b", "--group", "other"); code != 0 {
			t.Fatal(out, stderr)
		}
	}
	code, out, stderr := invoke(t, "start", "--group", "work", "--json")
	if code != 5 || len(adapter.startCalls) != 1 || adapter.startCalls[0] != "a" {
		t.Fatalf("started %v; exit=%d %s %s", adapter.startCalls, code, out, stderr)
	}
}

func TestManagePreviewRejectsReservedName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := newFakeServiceAdapter(filepath.Join(home, "native"))
	invoke := useFakeServiceAdapter(t, adapter)
	for _, args := range [][]string{{"add", "db", "-D", "1080", "me@example.com"}, {"unmanage", "db"}} {
		if code, out, stderr := invoke(t, args...); code != 0 {
			t.Fatal(out, stderr)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "state", "core", "services", "alias.json"), []byte(`{"recordRevision":999}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := invoke(t, "manage", "fake-db", "--name", "alias", "--dry-run", "--json"); code == 0 {
		t.Fatal(out, stderr)
	}
}

// The service lock creates a bounded context. Advance the file at that
// boundary without relying on a sleep or racing a scheduled goroutine.
type lockBoundaryContext struct {
	context.Context
	advance func()
}

func (c *lockBoundaryContext) Deadline() (time.Time, bool) {
	if c.advance != nil {
		fn := c.advance
		c.advance = nil
		fn()
	}
	return c.Context.Deadline()
}

func TestForegroundRechecksFormatAfterWaiting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	adapter := newFakeServiceAdapter(filepath.Join(home, "native"))
	invoke := useFakeServiceAdapter(t, adapter)
	if code, out, stderr := invoke(t, "add", "db", "-D", "1080", "me@example.com"); code != 0 {
		t.Fatal(out, stderr)
	}
	records, err := serviceRecordStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := records.Remove("db"); err != nil {
		t.Fatal(err)
	}
	store, err := connectionStore(options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := &lockBoundaryContext{Context: t.Context(), advance: func() {
		if err := os.WriteFile(store.Path(), []byte(`{"configVersion":999}`), 0600); err != nil {
			t.Fatal(err)
		}
	}}
	err = runNamed(ctx, "db", IO{Out: io.Discard, Err: io.Discard}, options{NonInteractive: true})
	if err == nil || !strings.Contains(err.Error(), "999") {
		t.Fatalf("foreground ignored format change: %v", err)
	}
}

func TestOpaqueImportRespectsServiceRecords(t *testing.T) {
	for _, existing := range []bool{false, true} {
		home := t.TempDir()
		t.Setenv("TUNLITE_HOME", home)
		source := filepath.Join(home, "import.json")
		const input = `{"configVersion":1,"kind":"ConnectionList","items":[{"kind":"Connection","metadata":{"name":"db"},"spec":{"driver":"example.test/fake","config":{}}}]}`
		if err := os.WriteFile(source, []byte(input), 0o600); err != nil {
			t.Fatal(err)
		}
		config := filepath.Join(home, "config", "connections.json")
		var original []byte
		args := []string{"import", source, "--json"}
		if existing {
			if code, out, stderr := invoke(t, args...); code != 0 {
				t.Fatalf("free import failed: %s %s", out, stderr)
			}
			var err error
			original, err = os.ReadFile(config)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(source, []byte(strings.Replace(input, `"config":{}`, `"config":{"new":1}`, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
			args = append(args, "--force")
		}
		record := filepath.Join(home, "state", "core", "services", "db.json")
		if err := os.MkdirAll(filepath.Dir(record), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(record, []byte(`{"recordRevision":999}`), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, extra := range [][]string{{"--dry-run"}, nil} {
			if code, out, stderr := invoke(t, append(args, extra...)...); code == 0 || !strings.Contains(out, "revision 999") {
				t.Errorf("future record ignored for %v: %s %s", args, out, stderr)
			}
		}
		if got, err := os.ReadFile(config); !existing && !os.IsNotExist(err) || existing && (err != nil || string(got) != string(original)) {
			t.Errorf("protected declaration changed: %s %v", got, err)
		}
	}
}
