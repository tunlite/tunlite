package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceRecordRejectsAmbiguousIdentity(t *testing.T) {
	store := NewStore(t.TempDir())
	const valid = `{"recordRevision":1,"connection":"db","serviceKey":"db","adapter":"launchd","scope":"user","mode":"stopped","unitName":"local.db"}`
	for name, raw := range map[string]string{
		"shadowed revision": strings.Replace(valid, "{", `{"recordRevision":2,`, 1),
		"shadowed identity": strings.Replace(valid, "{", `{"UNITNAME":"local.other",`, 1),
		"missing adapter":   strings.Replace(valid, `"adapter":"launchd",`, "", 1),
		"missing unit":      strings.Replace(valid, `,"unitName":"local.db"`, "", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(store.path("db"), []byte(raw), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.Load("db"); err == nil {
				t.Fatal("accepted an ambiguous or incomplete service identity")
			}
		})
	}
}

func TestServiceStoreProtectsNewerRecord(t *testing.T) {
	const future = `{"recordRevision":2,"connection":"db","newBinding":{"id":1}}`
	store := NewStore(t.TempDir())
	if err := os.WriteFile(store.path("db"), []byte(future), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Load("db"); err == nil || !strings.Contains(err.Error(), "unsupported service record revision 2") {
		t.Errorf("expected revision error before decoding future fields, got %v", err)
	}
	current := Record{Connection: "db", Adapter: "launchd", Scope: ScopeUser, Mode: ModeStopped, UnitName: "local.db"}
	if err := store.Write(context.Background(), current); err == nil {
		t.Error("overwrote future record")
	}
	if err := store.Remove("db"); err == nil {
		t.Error("removed future record")
	}
	if raw, err := os.ReadFile(store.path("db")); err != nil || string(raw) != future {
		t.Fatalf("record changed: %q, %v", raw, err)
	}
}

func TestFindBindingProtectsRelabelledArtifact(t *testing.T) {
	store := NewStore(t.TempDir())
	record := Record{Connection: "db", Adapter: "launchd", Scope: ScopeUser, Mode: ModeStopped, UnitName: "local.db", ArtifactPath: filepath.Join(t.TempDir(), "db.plist")}
	if err := store.Write(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	ref := record.Reference()
	ref.UnitName = "local.renamed"
	if bound, found, err := store.FindBinding(ref, "new"); err != nil || !found || bound.Connection != "db" {
		t.Fatalf("same artifact with different label escaped ownership check: %+v, %v, %v", bound, found, err)
	}
}
