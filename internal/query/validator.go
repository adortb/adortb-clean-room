package query

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidationError 描述 SQL 验证失败原因
type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("sql validation failed: %s", e.Reason)
}

// allowedAggregates 允许的聚合函数（大写）
var allowedAggregates = map[string]bool{
	"COUNT": true, "SUM": true, "AVG": true, "MIN": true, "MAX": true,
}

// 禁止的 SQL 关键字（DML / DDL / 危险操作）
var forbiddenKeywords = []string{
	"INSERT", "UPDATE", "DELETE", "DROP", "CREATE", "ALTER",
	"TRUNCATE", "EXEC", "EXECUTE", "UNION", "INTERSECT", "EXCEPT",
}

// 必须以 SELECT 开头（不含子查询）
var selectPrefixRe = regexp.MustCompile(`(?i)^\s*SELECT\s+`)

// 禁止 SELECT *
var selectStarRe = regexp.MustCompile(`(?i)SELECT\s+\*`)

// 子查询检测（括号内含 SELECT）
var subqueryRe = regexp.MustCompile(`(?i)\(\s*SELECT\s+`)

// 必须包含聚合函数或 GROUP BY，保证是聚合查询
var aggregateFuncRe = regexp.MustCompile(`(?i)\b(COUNT|SUM|AVG|MIN|MAX)\s*\(`)

// FROM 子句必须存在
var fromRe = regexp.MustCompile(`(?i)\bFROM\b`)

// Validator SQL 沙箱验证器
type Validator struct{}

// NewValidator 创建验证器
func NewValidator() *Validator {
	return &Validator{}
}

// Validate 检查 SQL 是否符合 Clean Room 白名单规则
func (v *Validator) Validate(sql string) error {
	normalized := strings.TrimSpace(sql)
	if normalized == "" {
		return &ValidationError{Reason: "sql is empty"}
	}

	// 必须以 SELECT 开头
	if !selectPrefixRe.MatchString(normalized) {
		return &ValidationError{Reason: "sql must start with SELECT"}
	}

	// 禁止 SELECT *
	if selectStarRe.MatchString(normalized) {
		return &ValidationError{Reason: "SELECT * is not allowed; list columns explicitly"}
	}

	// 禁止子查询
	if subqueryRe.MatchString(normalized) {
		return &ValidationError{Reason: "subqueries are not allowed"}
	}

	// 禁止危险关键字
	upper := strings.ToUpper(normalized)
	for _, kw := range forbiddenKeywords {
		// 词边界检查
		re := regexp.MustCompile(`\b` + kw + `\b`)
		if re.MatchString(upper) {
			return &ValidationError{Reason: fmt.Sprintf("keyword %q is not allowed", kw)}
		}
	}

	// 必须包含 FROM
	if !fromRe.MatchString(normalized) {
		return &ValidationError{Reason: "sql must contain FROM clause"}
	}

	// 必须包含聚合函数（防止裸查询暴露原始数据）
	if !aggregateFuncRe.MatchString(normalized) {
		return &ValidationError{Reason: "sql must contain at least one aggregate function (COUNT/SUM/AVG/MIN/MAX)"}
	}

	return nil
}

// IsValidationError 判断是否为验证错误
func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}
