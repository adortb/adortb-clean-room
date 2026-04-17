package query

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// TemplateParam SQL 模板中的参数占位符
type TemplateParam struct {
	Name  string
	Value string
}

// Sandbox SQL 沙箱，负责模板渲染和最终安全校验
type Sandbox struct {
	validator *Validator
	// 允许的表名集合（由 executor 注入，防止访问未授权表）
	allowedTables map[string]bool
}

// NewSandbox 创建 SQL 沙箱
func NewSandbox(validator *Validator, allowedTables []string) *Sandbox {
	tables := make(map[string]bool, len(allowedTables))
	for _, t := range allowedTables {
		tables[strings.ToLower(t)] = true
	}
	return &Sandbox{validator: validator, allowedTables: tables}
}

// Render 将 SQL 模板中的 {{param}} 替换为参数值（只允许字母数字下划线）
func (s *Sandbox) Render(sqlTemplate string, params []TemplateParam) (string, error) {
	result := sqlTemplate
	for _, p := range params {
		if !isAlphanumeric(p.Name) {
			return "", fmt.Errorf("invalid param name %q: only alphanumeric and underscore allowed", p.Name)
		}
		if !isAlphanumeric(p.Value) {
			return "", fmt.Errorf("invalid param value %q for %q: only alphanumeric and underscore allowed", p.Value, p.Name)
		}
		placeholder := "{{" + p.Name + "}}"
		result = strings.ReplaceAll(result, placeholder, p.Value)
	}
	// 检查是否有未替换的占位符
	if strings.Contains(result, "{{") {
		return "", fmt.Errorf("unresolved template params in sql")
	}
	return result, nil
}

// Prepare 渲染并验证 SQL，返回可执行的 SQL 字符串
func (s *Sandbox) Prepare(ctx context.Context, sqlTemplate string, params []TemplateParam) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	rendered, err := s.Render(sqlTemplate, params)
	if err != nil {
		return "", fmt.Errorf("render template: %w", err)
	}

	if err := s.validator.Validate(rendered); err != nil {
		return "", err
	}

	if err := s.validateTables(rendered); err != nil {
		return "", err
	}

	return rendered, nil
}

// validateTables 检查 SQL 中引用的表是否在允许列表内
func (s *Sandbox) validateTables(sql string) error {
	if len(s.allowedTables) == 0 {
		return nil
	}
	// 简单提取 FROM 和 JOIN 后的表名
	tableRe := regexp.MustCompile(`(?i)\b(?:FROM|JOIN)\s+([a-zA-Z_][a-zA-Z0-9_]*)`)
	matches := tableRe.FindAllStringSubmatch(sql, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		table := strings.ToLower(m[1])
		if !s.allowedTables[table] {
			return &ValidationError{Reason: fmt.Sprintf("table %q is not allowed in this clean room", table)}
		}
	}
	return nil
}

var alphanumericRe = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func isAlphanumeric(s string) bool {
	return s != "" && alphanumericRe.MatchString(s)
}
