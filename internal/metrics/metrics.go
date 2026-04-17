package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	QueryRunTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "clean_room_query_runs_total",
		Help: "Total number of clean room query executions",
	}, []string{"room_id", "status"})

	QueryRunDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "clean_room_query_run_duration_seconds",
		Help:    "Query execution duration in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"room_id"})

	BudgetConsumed = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "clean_room_budget_consumed_epsilon",
		Help: "Privacy budget consumed today per room",
	}, []string{"room_id"})

	DatasetRowsLoaded = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "clean_room_dataset_rows_loaded_total",
		Help: "Total rows loaded into datasets",
	}, []string{"room_id", "dataset_id"})

	KAnonymityRejections = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "clean_room_k_anonymity_rejections_total",
		Help: "Queries rejected due to k-anonymity violations",
	}, []string{"room_id"})
)

// Handler 返回 Prometheus metrics handler
func Handler() http.Handler {
	return promhttp.Handler()
}
