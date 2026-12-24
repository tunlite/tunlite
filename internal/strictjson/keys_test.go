package strictjson

import "testing"

func TestValidateKeys(t *testing.T) {
	for _, input := range []string{
		`{"items":[{"name":"a"},{"name":"b"}]}`,
		`{"n":1e500,"nested":{"n":0}}`,
	} {
		if err := ValidateKeys([]byte(input)); err != nil {
			t.Errorf("valid input %q: %v", input, err)
		}
	}
	for _, input := range []string{
		`{"kind":1,"\u212Aind":2}`,
		`[{"host":"a","HOST":"b"}]`,
		`{"k":1,"\u006b":2}`,
		`{"items":[}`,
		`{} {}`,
		"{\"value\":\"\xff\"}",
	} {
		if err := ValidateKeys([]byte(input)); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
