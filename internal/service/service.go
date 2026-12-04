package service

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go-streaming-analytics/internal/analytics"
	"go-streaming-analytics/internal/store"
	"io"
	"net/http"
	"regexp"
	"time"
)

var requests = promauto.NewCounterVec(prometheus.CounterOpts{Name: "stream_http_requests_total", Help: "HTTP requests"}, []string{"route", "status"})
var latency = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "stream_http_duration_seconds", Help: "Request duration", Buckets: []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2}}, []string{"route"})
var processed = promauto.NewCounter(prometheus.CounterOpts{Name: "stream_events_total", Help: "Committed events"})
var anomalies = promauto.NewCounter(prometheus.CounterOpts{Name: "stream_anomalies_total", Help: "Events with CPU or RPS anomaly"})
var queue = promauto.NewGauge(prometheus.GaugeOpts{Name: "stream_queue_depth", Help: "Pending jobs"})
var devicePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type Job struct {
	ctx    context.Context
	metric analytics.Metric
	reply  chan outcome
}
type outcome struct {
	result analytics.Result
	err    error
}
type Service struct {
	Store *store.Store
	jobs  chan Job
}

func New(ctx context.Context, st *store.Store, workers int) *Service {
	s := &Service{Store: st, jobs: make(chan Job, 1024)}
	for i := 0; i < workers; i++ {
		go s.worker(ctx)
	}
	return s
}
func (s *Service) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-s.jobs:
			queue.Dec()
			r, err := s.Store.Update(j.ctx, j.metric)
			if err == nil {
				processed.Inc()
				if r.CPU.Anomaly || r.RPS.Anomaly {
					anomalies.Inc()
				}
			}
			j.reply <- outcome{r, err}
		}
	}
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	respond(w, status, map[string]string{"error": msg})
}

type measuredWriter struct {
	http.ResponseWriter
	status int
}

func (w *measuredWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func Measure(route string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		mw := &measuredWriter{w, 200}
		defer func() {
			status := "success"
			if mw.status >= 400 {
				status = "error"
			}
			requests.WithLabelValues(route, status).Inc()
			latency.WithLabelValues(route).Observe(time.Since(start).Seconds())
		}()
		h(mw, r)
	}
}
func (s *Service) Ingest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "POST required")
		return
	}
	var m analytics.Metric
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		fail(w, 400, "invalid JSON")
		return
	}
	if d.Decode(new(any)) != io.EOF {
		fail(w, 400, "expected one JSON object")
		return
	}
	if !devicePattern.MatchString(m.DeviceID) || m.Timestamp.IsZero() || m.CPU < 0 || m.CPU > 100 || m.RPS < 0 || m.RPS > 1e12 {
		fail(w, 400, "invalid metric")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	j := Job{ctx, m, make(chan outcome, 1)}
	queue.Inc()
	select {
	case s.jobs <- j:
	default:
		queue.Dec()
		fail(w, 503, "queue full")
		return
	}
	select {
	case out := <-j.reply:
		if out.err != nil {
			fail(w, 503, "storage unavailable or contention")
			return
		}
		respond(w, 200, out.result)
	case <-ctx.Done():
		fail(w, 504, "processing timeout")
	}
}
func (s *Service) Analyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, 405, "GET required")
		return
	}
	id := r.URL.Query().Get("device_id")
	if !devicePattern.MatchString(id) {
		fail(w, 400, "invalid device_id")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	result, err := s.Store.Read(ctx, id, r.URL.Query().Get("cache") != "0")
	if errors.Is(err, store.ErrMissing) {
		fail(w, 404, "device not found")
		return
	}
	if err != nil {
		fail(w, 503, "storage unavailable")
		return
	}
	respond(w, 200, result)
}
func (s *Service) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if s.Store.Client.Ping(ctx).Err() != nil {
		fail(w, 503, "redis unavailable")
		return
	}
	respond(w, 200, map[string]string{"status": "ready"})
}
func Health(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, map[string]string{"status": "ok"})
}
