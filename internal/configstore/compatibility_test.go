package configstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAmbiguousDocumentCannotBeRewritten(t *testing.T) {
	for name, raw := range map[string]string{
		"repeated version":  `{"configVersion":2,"configVersion":1,"kind":"ConnectionList","items":[]}`,
		"alias":             `{"configVersion":2,"ConfigVersion":1,"kind":"ConnectionList","items":[]}`,
		"wrong case":        `{"CONFIGVERSION":1,"kind":"ConnectionList","items":[]}`,
		"escaped duplicate": `{"configVersion":1,"kind":"ConnectionList","items":[{}],"\u0069tems":[]}`,
		"driver duplicate":  `{"configVersion":1,"kind":"ConnectionList","items":[{"kind":"Connection","metadata":{"name":"db"},"spec":{"driver":"example.test/fake","config":{"host":"a","host":"b"}}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "connections.json")
			if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
				t.Fatal(err)
			}
			err := New(path).Update(t.Context(), func(*Document) error {
				t.Error("called mutation on ambiguous input")
				return nil
			})
			if err == nil {
				t.Error("expected rejection")
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != raw {
				t.Fatalf("input changed: %s %v", after, err)
			}
		})
	}
}

func TestVersionErrorPrecedesInterpretation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.json")
	for _, tc := range []struct{ raw, reason string }{
		{`{"kind":"ConnectionList","items":"uninterpreted"}`, "missing configVersion"},
		{`{"configVersion":2,"items":"uninterpreted"}`, "upgrade"},
	} {
		if err := os.WriteFile(path, []byte(tc.raw), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := New(path).Load()
		if err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Errorf("want %q, got %v", tc.reason, err)
		}
		var version *UnsupportedConfigVersionError
		if tc.reason == "upgrade" && (!errors.As(err, &version) || version.Found != 2) {
			t.Errorf("version error lost: %v", err)
		}
	}
}
