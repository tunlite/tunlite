package service

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestEmbeddedPlanRejectsUnknownNativeSemantics(t *testing.T) {
	raw, err := json.Marshal(testPlan())
	if err != nil {
		t.Fatal(err)
	}
	future := append([]byte(`{"futureSecurityPolicy":"required",`), raw[1:]...)
	if _, err := decodeEmbeddedPlan(base64.RawStdEncoding.EncodeToString(future)); err == nil {
		t.Fatal("accepted embedded plan with unrecognized behavior")
	}
}
