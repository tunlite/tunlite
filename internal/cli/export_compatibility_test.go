package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportCannotOverwriteLiveConfiguration(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	dir := filepath.Join(home, "config")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "connections.json")
	raw := `{"configVersion":1,"kind":"ConnectionList","items":[]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(home, "alias")
	destinations := []string{path, path + ".lock", path + ".lock.guard"}
	if err := os.Symlink(dir, alias); err == nil {
		destinations = append(destinations, filepath.Join(alias, "connections.json"))
	} else {
		t.Logf("directory alias unavailable: %v", err)
	}
	for _, dst := range destinations {
		for _, extra := range [][]string{{"--dry-run"}, nil} {
			args := append([]string{"export", "--output", dst, "--force"}, extra...)
			if code, out, stderr := invoke(t, args...); code == 0 {
				t.Errorf("accepted %v: %s %s", args, out, stderr)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != raw {
				t.Fatalf("live config changed: %s %v", after, err)
			}
		}
	}
	backup := filepath.Join(dir, "backup.json")
	if err := os.WriteFile(backup, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := invoke(t, "export", "--output", backup, "--force"); code != 0 {
		t.Fatalf("ordinary export failed: %s %s", out, stderr)
	}
}

func TestExportCannotWriteServiceDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	dir := filepath.Join(home, "state", "core", "services")
	alias := filepath.Join(home, "alias")
	assertRejected := func(path string) {
		t.Helper()
		for _, extra := range [][]string{{"--dry-run"}, nil} {
			args := append([]string{"export", "--output", path, "--force"}, extra...)
			if code, out, stderr := invoke(t, args...); code == 0 {
				t.Errorf("accepted %v: %s %s", args, out, stderr)
			}
		}
	}
	assertRejected(filepath.Join(dir, "new.json"))
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("created services directory: %v", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	destinations := []string{dir}
	if err := os.Symlink(dir, alias); err == nil {
		destinations = append(destinations, alias)
	}
	for _, name := range []string{"db.json", "db.json.lock", "db.run.lock", ".bindings.lock"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, dest := range destinations {
			assertRejected(filepath.Join(dest, name))
		}
		if after, err := os.ReadFile(path); err != nil || string(after) != "original" {
			t.Fatalf("service data changed: %s %v", after, err)
		}
	}
	assertRejected(filepath.Join(destinations[len(destinations)-1], "nested", "new.json"))
	if code, out, stderr := invoke(t, "export", "--output", filepath.Join(dir+"-backup", "db.json")); code != 0 {
		t.Fatalf("ordinary export failed: %s %s", out, stderr)
	}
}

func TestSchemaCannotOverwriteLiveData(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	for _, path := range []string{filepath.Join(home, "config", "connections.json"), filepath.Join(home, "state", "core", "services", "db.json")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, extra := range [][]string{{"--dry-run"}, nil} {
			args := append([]string{"schema", "connection", "--output", path, "--force"}, extra...)
			if code, out, stderr := invoke(t, args...); code == 0 {
				t.Errorf("accepted %v: %s %s", args, out, stderr)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != "original" {
				t.Fatalf("live data changed: %s %v", after, err)
			}
		}
	}
}

func TestExportDoesNotReplaceSymlinkedServiceRecord(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	path := filepath.Join(home, "state", "core", "services", "db.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(home, "record")
	if err := os.WriteFile(target, []byte("record"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skip(err)
	}
	if code, out, stderr := invoke(t, "export", "--output", path, "--force"); code == 0 {
		t.Errorf("accepted symlinked record: %s %s", out, stderr)
	}
	if got, err := os.Readlink(path); err != nil || got != target {
		t.Fatalf("record link changed: %q %v", got, err)
	}
}

func TestDocumentOutputCannotReserveStoragePaths(t *testing.T) {
	for _, suffix := range []string{"", ".lock", ".lock.guard"} {
		home := t.TempDir()
		t.Setenv("TUNLITE_HOME", home)
		path := filepath.Join(home, "config", "connections.json"+suffix)
		rejectDocumentOutput(t, filepath.Join(path, "backup"))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("reserved config path created: %s %v", path, err)
		}
	}
}

func TestDocumentOutputProtectsServiceSymlinks(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	dir := filepath.Join(home, "state", "core", "services")
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := os.Symlink(target, dir); err != nil {
		t.Skip(err)
	}
	record := filepath.Join(home, "external-record")
	if err := os.WriteFile(record, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(record, filepath.Join(dir, "db.json")); err != nil {
		t.Fatal(err)
	}
	rejectDocumentOutput(t, record)
	rejectDocumentOutput(t, dir)
	if got, err := os.ReadFile(filepath.Join(dir, "db.json")); err != nil || string(got) != "original" {
		t.Fatalf("service link or contents changed: %s %v", got, err)
	}
}

func rejectDocumentOutput(t *testing.T, path string) {
	t.Helper()
	for _, cmd := range []string{"schema", "export"} {
		for _, extra := range [][]string{{"--dry-run"}, nil} {
			args := append([]string{cmd, "--output", path, "--force"}, extra...)
			if code, out, stderr := invoke(t, args...); code == 0 {
				t.Errorf("accepted %v: %s %s", args, out, stderr)
			}
		}
	}
}
