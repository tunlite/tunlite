// Package strictjson checks persisted JSON before encoding/json binds it to structs.
package strictjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ValidateKeys rejects ambiguous objects before a later field can replace or
// merge with an earlier one. Struct decoding in encoding/json folds case.
func ValidateKeys(raw []byte) error {
	if !utf8.Valid(raw) {
		return errors.New("invalid UTF-8 in JSON")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := checkValue(d); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		if err == nil {
			return errors.New("more than one JSON value")
		}
		return err
	}
	return nil
}

func checkValue(d *json.Decoder) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	seen := make(map[string]struct{})
	for d.More() {
		if delim == '{' {
			token, err := d.Token()
			if err != nil {
				return err
			}
			key, ok := token.(string)
			if !ok {
				return errors.New("expected JSON object key")
			}
			folded := strings.Map(foldRune, key)
			if _, exists := seen[folded]; exists {
				return fmt.Errorf("duplicate JSON field %q", key)
			}
			seen[folded] = struct{}{}
		}
		if err := checkValue(d); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

// Canonicalize each Unicode simple-fold cycle to its smallest rune.
func foldRune(r rune) rune {
	for {
		next := unicode.SimpleFold(r)
		if next <= r {
			return next
		}
		r = next
	}
}
