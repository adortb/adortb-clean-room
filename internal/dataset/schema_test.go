package dataset_test

import (
	"testing"

	"github.com/adortb/adortb-clean-room/internal/dataset"
)

func TestParseSchema_Valid(t *testing.T) {
	raw := `[{"name":"user_id","type":"string","pii":true},{"name":"revenue","type":"float","pii":false}]`
	s, err := dataset.ParseSchema([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(s.Fields))
	}
	pii := s.PIIFields()
	if len(pii) != 1 || pii[0] != "user_id" {
		t.Errorf("pii fields = %v, want [user_id]", pii)
	}
}

func TestParseSchema_DuplicateField(t *testing.T) {
	raw := `[{"name":"x","type":"string"},{"name":"x","type":"int"}]`
	_, err := dataset.ParseSchema([]byte(raw))
	if err == nil {
		t.Error("expected error for duplicate field names")
	}
}

func TestParseSchema_InvalidType(t *testing.T) {
	raw := `[{"name":"x","type":"unknown"}]`
	_, err := dataset.ParseSchema([]byte(raw))
	if err == nil {
		t.Error("expected error for invalid field type")
	}
}

func TestParseSchema_Empty(t *testing.T) {
	_, err := dataset.ParseSchema([]byte(`[]`))
	if err == nil {
		t.Error("expected error for empty schema")
	}
}
