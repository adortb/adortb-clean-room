package dataset

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

// Row 代表数据集的一行，key 为字段名
type Row map[string]any

// LoadResult 数据加载结果
type LoadResult struct {
	RowCount int64
	Errors   []string
}

// Loader 负责将 CSV/JSONL 数据加载并做 PII hash 处理
type Loader struct {
	schema  *Schema
	mu      sync.Mutex
	rows    []Row
}

// NewLoader 创建 Loader
func NewLoader(schema *Schema) *Loader {
	return &Loader{schema: schema}
}

// LoadCSV 从 CSV reader 加载数据（首行为 header）
func (l *Loader) LoadCSV(ctx context.Context, r io.Reader) (*LoadResult, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	if err := l.validateHeader(header); err != nil {
		return nil, err
	}

	result := &LoadResult{}
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("row %d: %v", result.RowCount+1, err))
			continue
		}
		row := l.buildRow(header, record)
		l.hashPIIFields(row)
		l.mu.Lock()
		l.rows = append(l.rows, row)
		l.mu.Unlock()
		result.RowCount++
	}
	return result, nil
}

// LoadJSONL 从 JSONL reader 加载数据（每行一个 JSON 对象）
func (l *Loader) LoadJSONL(ctx context.Context, r io.Reader) (*LoadResult, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1<<20), 1<<20) // 1MB 行缓冲

	result := &LoadResult{}
	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var row Row
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("line %d: %v", result.RowCount+1, err))
			continue
		}
		l.hashPIIFields(row)
		l.mu.Lock()
		l.rows = append(l.rows, row)
		l.mu.Unlock()
		result.RowCount++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan jsonl: %w", err)
	}
	return result, nil
}

// Rows 返回已加载的行（只读）
func (l *Loader) Rows() []Row {
	l.mu.Lock()
	defer l.mu.Unlock()
	cp := make([]Row, len(l.rows))
	copy(cp, l.rows)
	return cp
}

// Reset 清空已加载数据
func (l *Loader) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rows = nil
}

func (l *Loader) validateHeader(header []string) error {
	fieldSet := make(map[string]struct{}, len(l.schema.Fields))
	for _, f := range l.schema.Fields {
		fieldSet[f.Name] = struct{}{}
	}
	for _, h := range header {
		if _, ok := fieldSet[h]; !ok {
			return fmt.Errorf("csv header field %q not in schema", h)
		}
	}
	return nil
}

func (l *Loader) buildRow(header []string, record []string) Row {
	row := make(Row, len(header))
	for i, h := range header {
		if i < len(record) {
			row[h] = record[i]
		}
	}
	return row
}

// hashPIIFields 对 PII 字段做 SHA-256 hash，原地修改
func (l *Loader) hashPIIFields(row Row) {
	for _, f := range l.schema.Fields {
		if !f.PII {
			continue
		}
		if v, ok := row[f.Name]; ok {
			raw := fmt.Sprintf("%v", v)
			h := sha256.Sum256([]byte(raw))
			row[f.Name] = hex.EncodeToString(h[:])
		}
	}
}
