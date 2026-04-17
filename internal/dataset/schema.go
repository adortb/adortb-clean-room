package dataset

import (
	"encoding/json"
	"fmt"
)

// FieldType 表示数据集字段类型
type FieldType string

const (
	FieldTypeString  FieldType = "string"
	FieldTypeInt     FieldType = "int"
	FieldTypeFloat   FieldType = "float"
	FieldTypeBool    FieldType = "bool"
	FieldTypeDate    FieldType = "date"
	FieldTypeDatetime FieldType = "datetime"
)

// Field 描述数据集的单个字段
type Field struct {
	Name string    `json:"name"`
	Type FieldType `json:"type"`
	PII  bool      `json:"pii"` // 是否为个人可识别信息（需 hash）
}

// Schema 描述数据集的结构
type Schema struct {
	Fields []Field `json:"fields"`
}

// ParseSchema 从 JSON 字节解析 Schema
func ParseSchema(data []byte) (*Schema, error) {
	var fields []Field
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("parse schema: %w", err)
	}
	s := &Schema{Fields: fields}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate 校验 schema 合法性
func (s *Schema) Validate() error {
	if len(s.Fields) == 0 {
		return fmt.Errorf("schema must have at least one field")
	}
	seen := make(map[string]struct{}, len(s.Fields))
	for _, f := range s.Fields {
		if f.Name == "" {
			return fmt.Errorf("field name cannot be empty")
		}
		if _, dup := seen[f.Name]; dup {
			return fmt.Errorf("duplicate field name: %s", f.Name)
		}
		seen[f.Name] = struct{}{}
		if !isValidFieldType(f.Type) {
			return fmt.Errorf("invalid field type %q for field %s", f.Type, f.Name)
		}
	}
	return nil
}

// FieldNames 返回所有字段名
func (s *Schema) FieldNames() []string {
	names := make([]string, len(s.Fields))
	for i, f := range s.Fields {
		names[i] = f.Name
	}
	return names
}

// PIIFields 返回所有 PII 字段名
func (s *Schema) PIIFields() []string {
	var pii []string
	for _, f := range s.Fields {
		if f.PII {
			pii = append(pii, f.Name)
		}
	}
	return pii
}

// ToJSON 序列化为 JSON
func (s *Schema) ToJSON() ([]byte, error) {
	return json.Marshal(s.Fields)
}

func isValidFieldType(t FieldType) bool {
	switch t {
	case FieldTypeString, FieldTypeInt, FieldTypeFloat, FieldTypeBool, FieldTypeDate, FieldTypeDatetime:
		return true
	}
	return false
}
