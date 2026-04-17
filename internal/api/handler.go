package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/adortb/adortb-clean-room/internal/dataset"
	"github.com/adortb/adortb-clean-room/internal/executor"
	"github.com/adortb/adortb-clean-room/internal/metrics"
	"github.com/adortb/adortb-clean-room/internal/privacy"
	"github.com/adortb/adortb-clean-room/internal/query"
	"github.com/adortb/adortb-clean-room/internal/room"
)

// Store 简单内存存储（生产中替换为 DB repository）
type Store struct {
	rooms    map[int64]*room.CleanRoom
	datasets map[int64]*DatasetRecord
	queries  map[int64]*room.QueryTemplate
	runs     map[int64]*RunRecord
	nextID   int64
}

// DatasetRecord 数据集记录
type DatasetRecord struct {
	ID           int64
	RoomID       int64
	Name         string
	OwnerTenantID int64
	Schema       *dataset.Schema
	RowCount     int64
	LoadedAt     time.Time
	Status       string
}

// RunRecord 执行结果记录
type RunRecord struct {
	ID      int64
	QueryID int64
	Result  *executor.RunResult
	Status  string
}

func newStore() *Store {
	return &Store{
		rooms:    make(map[int64]*room.CleanRoom),
		datasets: make(map[int64]*DatasetRecord),
		queries:  make(map[int64]*room.QueryTemplate),
		runs:     make(map[int64]*RunRecord),
	}
}

func (s *Store) nextIDVal() int64 {
	s.nextID++
	return s.nextID
}

// Handler HTTP 处理器
type Handler struct {
	store   *Store
	budget  *privacy.BudgetManager
	runner  *executor.Runner
}

// NewHandler 创建 API 处理器
func NewHandler(budget *privacy.BudgetManager, runner *executor.Runner) *Handler {
	return &Handler{
		store:  newStore(),
		budget: budget,
		runner: runner,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/rooms", h.createRoom)
	mux.HandleFunc("GET /v1/rooms", h.listRooms)
	mux.HandleFunc("POST /v1/rooms/{id}/datasets", h.uploadDataset)
	mux.HandleFunc("POST /v1/rooms/{id}/queries", h.submitQuery)
	mux.HandleFunc("POST /v1/queries/{id}/approve", h.approveQuery)
	mux.HandleFunc("POST /v1/queries/{id}/run", h.runQuery)
	mux.HandleFunc("GET /v1/runs/{id}", h.getRun)
	mux.HandleFunc("GET /v1/rooms/{id}/budget", h.getRoomBudget)
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics.Handler().ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func (h *Handler) createRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name               string  `json:"name"`
		OwnerTenantID      int64   `json:"owner_tenant_id"`
		ParticipantTenants []int64 `json:"participant_tenants"`
		EpsilonDaily       float64 `json:"privacy_epsilon_daily"`
		MinK               int     `json:"min_k_anonymity"`
	}
	req.EpsilonDaily = 1.0
	req.MinK = 50

	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cr, err := room.NewCleanRoom(req.Name, req.OwnerTenantID, req.ParticipantTenants, req.EpsilonDaily, req.MinK)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cr.ID = h.store.nextIDVal()
	h.store.rooms[cr.ID] = cr
	h.budget.Init(cr.ID, cr.PrivacyEpsilonDaily)

	writeJSON(w, http.StatusCreated, cr)
}

func (h *Handler) listRooms(w http.ResponseWriter, r *http.Request) {
	list := make([]*room.CleanRoom, 0, len(h.store.rooms))
	for _, cr := range h.store.rooms {
		list = append(list, cr)
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) uploadDataset(w http.ResponseWriter, r *http.Request) {
	roomID, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cr, ok := h.store.rooms[roomID]
	if !ok {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}

	var req struct {
		Name          string          `json:"name"`
		OwnerTenantID int64           `json:"owner_tenant_id"`
		SchemaJSON    json.RawMessage `json:"schema_json"`
		Format        string          `json:"format"` // "csv" or "jsonl"
		Data          string          `json:"data"`   // base64 or raw string
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !cr.HasTenant(req.OwnerTenantID) {
		writeError(w, http.StatusForbidden, "tenant not in room")
		return
	}

	schema, err := dataset.ParseSchema(req.SchemaJSON)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid schema: %v", err))
		return
	}

	loader := dataset.NewLoader(schema)
	var result *dataset.LoadResult
	dataReader := strings.NewReader(req.Data)

	switch req.Format {
	case "csv":
		result, err = loader.LoadCSV(r.Context(), dataReader)
	case "jsonl":
		result, err = loader.LoadJSONL(r.Context(), dataReader)
	default:
		writeError(w, http.StatusBadRequest, "format must be csv or jsonl")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("load data: %v", err))
		return
	}

	rec := &DatasetRecord{
		ID:            h.store.nextIDVal(),
		RoomID:        roomID,
		Name:          req.Name,
		OwnerTenantID: req.OwnerTenantID,
		Schema:        schema,
		RowCount:      result.RowCount,
		LoadedAt:      time.Now(),
		Status:        "active",
	}
	h.store.datasets[rec.ID] = rec

	writeJSON(w, http.StatusCreated, map[string]any{
		"dataset_id": rec.ID,
		"row_count":  result.RowCount,
		"errors":     result.Errors,
	})
}

func (h *Handler) submitQuery(w http.ResponseWriter, r *http.Request) {
	roomID, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, ok := h.store.rooms[roomID]; !ok {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}

	var req struct {
		Name        string `json:"name"`
		SQLTemplate string `json:"sql_template"`
		CreatedBy   int64  `json:"created_by"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 预先验证 SQL
	v := query.NewValidator()
	if err := v.Validate(req.SQLTemplate); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	qt := room.NewQueryTemplate(roomID, req.Name, req.SQLTemplate, req.CreatedBy)
	qt.ID = h.store.nextIDVal()
	h.store.queries[qt.ID] = qt

	writeJSON(w, http.StatusCreated, qt)
}

func (h *Handler) approveQuery(w http.ResponseWriter, r *http.Request) {
	qid, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	qt, ok := h.store.queries[qid]
	if !ok {
		writeError(w, http.StatusNotFound, "query not found")
		return
	}

	var req struct {
		TenantID int64 `json:"tenant_id"`
		Approve  bool  `json:"approve"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cr := h.store.rooms[qt.RoomID]
	if !cr.HasTenant(req.TenantID) {
		writeError(w, http.StatusForbidden, "tenant not in room")
		return
	}

	if req.Approve {
		if err := qt.Approve(req.TenantID); err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		qt.CheckApproved(cr.AllTenants())
	} else {
		qt.Reject(req.TenantID)
	}

	writeJSON(w, http.StatusOK, qt)
}

func (h *Handler) runQuery(w http.ResponseWriter, r *http.Request) {
	qid, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	qt, ok := h.store.queries[qid]
	if !ok {
		writeError(w, http.StatusNotFound, "query not found")
		return
	}

	var req struct {
		InitiatedBy int64                  `json:"initiated_by"`
		Params      map[string]string      `json:"params"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cr := h.store.rooms[qt.RoomID]

	var tplParams []query.TemplateParam
	for k, v := range req.Params {
		tplParams = append(tplParams, query.TemplateParam{Name: k, Value: v})
	}

	runReq := &executor.RunRequest{
		QueryTemplate: qt,
		CleanRoom:     cr,
		Params:        tplParams,
		InitiatedBy:   req.InitiatedBy,
	}

	result, err := h.runner.Run(r.Context(), runReq)
	if err != nil {
		if privacy.IsKAnonymityError(err) {
			metrics.KAnonymityRejections.WithLabelValues(strconv.FormatInt(cr.ID, 10)).Inc()
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rec := &RunRecord{
		ID:      h.store.nextIDVal(),
		QueryID: qid,
		Result:  result,
		Status:  "completed",
	}
	h.store.runs[rec.ID] = rec

	metrics.QueryRunTotal.WithLabelValues(strconv.FormatInt(cr.ID, 10), "success").Inc()

	writeJSON(w, http.StatusOK, map[string]any{
		"run_id":               rec.ID,
		"epsilon_used":         result.EpsilonUsed,
		"k_anonymity_achieved": result.KAnonymityAchieved,
		"rows":                 result.Rows,
	})
}

func (h *Handler) getRun(w http.ResponseWriter, r *http.Request) {
	runID, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rec, ok := h.store.runs[runID]
	if !ok {
		writeError(w, http.StatusNotFound, "run not found")
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) getRoomBudget(w http.ResponseWriter, r *http.Request) {
	roomID, err := pathIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	remaining, err := h.budget.Remaining(roomID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"room_id":   roomID,
		"remaining": remaining,
	})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, v any) error {
	defer io.Copy(io.Discard, r.Body) //nolint:errcheck
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid request body: %w", err)
	}
	return nil
}

func pathIDParam(r *http.Request, key string) (int64, error) {
	val := r.PathValue(key)
	if val == "" {
		return 0, fmt.Errorf("missing path param: %s", key)
	}
	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %v", key, err)
	}
	return id, nil
}
