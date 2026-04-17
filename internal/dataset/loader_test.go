package dataset_test

import (
	"context"
	"strings"
	"testing"

	"github.com/adortb/adortb-clean-room/internal/dataset"
)

var testSchema *dataset.Schema

func init() {
	raw := `[{"name":"user_id","type":"string","pii":true},{"name":"country","type":"string","pii":false}]`
	var err error
	testSchema, err = dataset.ParseSchema([]byte(raw))
	if err != nil {
		panic(err)
	}
}

func TestLoadCSV_Basic(t *testing.T) {
	csv := "user_id,country\nalice,US\nbob,CN\n"
	l := dataset.NewLoader(testSchema)
	result, err := l.LoadCSV(context.Background(), strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RowCount != 2 {
		t.Errorf("row count = %d, want 2", result.RowCount)
	}
	rows := l.Rows()
	// user_id 应已被 hash（64 字符 hex）
	for _, r := range rows {
		uid, ok := r["user_id"].(string)
		if !ok || len(uid) != 64 {
			t.Errorf("user_id should be SHA-256 hex (64 chars), got %v", r["user_id"])
		}
	}
}

func TestLoadJSONL_Basic(t *testing.T) {
	data := `{"user_id":"alice","country":"US"}` + "\n" + `{"user_id":"bob","country":"CN"}` + "\n"
	l := dataset.NewLoader(testSchema)
	result, err := l.LoadJSONL(context.Background(), strings.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RowCount != 2 {
		t.Errorf("row count = %d, want 2", result.RowCount)
	}
}

func TestLoadCSV_InvalidHeader(t *testing.T) {
	csv := "unknown_field,country\nalice,US\n"
	l := dataset.NewLoader(testSchema)
	_, err := l.LoadCSV(context.Background(), strings.NewReader(csv))
	if err == nil {
		t.Error("expected error for unknown field in header")
	}
}
