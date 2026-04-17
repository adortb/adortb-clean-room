package query_test

import (
	"testing"

	"github.com/adortb/adortb-clean-room/internal/query"
)

func TestValidator_ValidSQL(t *testing.T) {
	v := query.NewValidator()
	cases := []struct {
		name string
		sql  string
	}{
		{
			name: "simple count",
			sql:  "SELECT COUNT(DISTINCT user_id) FROM dataset_a",
		},
		{
			name: "join with group by",
			sql:  `SELECT COUNT(DISTINCT a.user_id) FROM dataset_a a JOIN dataset_b b ON a.hash = b.hash GROUP BY a.segment`,
		},
		{
			name: "sum aggregate",
			sql:  "SELECT SUM(revenue) FROM dataset_a WHERE country = 'US' GROUP BY category",
		},
		{
			name: "avg aggregate",
			sql:  "SELECT AVG(cpm), COUNT(id) FROM dataset_a GROUP BY platform",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := v.Validate(tc.sql); err != nil {
				t.Errorf("expected valid sql, got error: %v", err)
			}
		})
	}
}

func TestValidator_InvalidSQL(t *testing.T) {
	v := query.NewValidator()
	cases := []struct {
		name   string
		sql    string
		reason string
	}{
		{
			name:   "select star",
			sql:    "SELECT * FROM dataset_a GROUP BY id",
			reason: "SELECT *",
		},
		{
			name:   "no aggregate",
			sql:    "SELECT user_id FROM dataset_a WHERE country='US'",
			reason: "aggregate",
		},
		{
			name:   "subquery",
			sql:    "SELECT COUNT(id) FROM (SELECT id FROM dataset_a) sub",
			reason: "subquery",
		},
		{
			name:   "union",
			sql:    "SELECT COUNT(id) FROM dataset_a UNION SELECT COUNT(id) FROM dataset_b",
			reason: "UNION",
		},
		{
			name:   "delete",
			sql:    "DELETE FROM dataset_a WHERE id=1",
			reason: "DELETE",
		},
		{
			name:   "insert",
			sql:    "INSERT INTO dataset_a VALUES (1)",
			reason: "INSERT",
		},
		{
			name:   "no from",
			sql:    "SELECT COUNT(1)",
			reason: "FROM",
		},
		{
			name:   "empty",
			sql:    "",
			reason: "empty",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := v.Validate(tc.sql)
			if err == nil {
				t.Errorf("expected validation error for %q, got nil", tc.reason)
			}
			if !query.IsValidationError(err) {
				t.Errorf("expected ValidationError, got %T", err)
			}
		})
	}
}
