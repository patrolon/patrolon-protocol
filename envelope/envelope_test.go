package envelope_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/patrolon/patrolon-protocol/envelope"
)

func TestExamplesAreValid(t *testing.T) {
	files, err := filepath.Glob("../examples/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var e envelope.Envelope
		if err := json.Unmarshal(raw, &e); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if err := e.Validate(); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestValidateRejectsWrongVersion(t *testing.T) {
	e := envelope.Envelope{V: 2, Type: "x", ID: "1"}
	if e.Validate() == nil {
		t.Fatal("expected error")
	}
}
