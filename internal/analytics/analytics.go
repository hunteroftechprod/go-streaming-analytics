package analytics

import (
	"math"
	"time"
)

const Window = 50
const Threshold = 2.0

type Metric struct {
	DeviceID  string    `json:"device_id"`
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	RPS       float64   `json:"rps"`
}

type Stats struct {
	Mean     float64 `json:"rolling_average"`
	Forecast float64 `json:"forecast"`
	Sigma    float64 `json:"standard_deviation"`
	Z        float64 `json:"z_score"`
	Anomaly  bool    `json:"anomaly"`
	Ready    bool    `json:"ready"`
}

type Result struct {
	Metric     Metric `json:"metric"`
	CPU        Stats  `json:"cpu"`
	RPS        Stats  `json:"rps"`
	WindowSize int    `json:"window_size"`
}

type State struct {
	History []Metric `json:"history"`
	Latest  Result   `json:"latest"`
}

func moments(values []float64) (mean, sigma float64) {
	if len(values) == 0 {
		return
	}
	for _, x := range values {
		mean += x
	}
	mean /= float64(len(values))
	for _, x := range values {
		sigma += (x - mean) * (x - mean)
	}
	sigma = math.Sqrt(sigma / float64(len(values)))
	return
}

func calculate(old []float64, current float64) Stats {
	mean, sigma := moments(old)
	s := Stats{Forecast: mean, Sigma: sigma, Ready: len(old) == Window}
	if s.Ready {
		if sigma > 1e-9 {
			s.Z = (current - mean) / sigma
		} else if math.Abs(current-mean) > 1e-9 {
			s.Z = math.Copysign(math.MaxFloat64, current-mean)
		}
		s.Anomaly = math.Abs(s.Z) > Threshold
	}
	if len(old) >= Window {
		old = old[len(old)-Window+1:]
	}
	s.Mean, _ = moments(append(old, current))
	return s
}

// State is ordered by successful atomic commits, not client timestamps.
// A separate window is maintained for each device across all replicas.
func Apply(previous State, m Metric) State {
	history := previous.History
	if len(history) > Window {
		history = history[len(history)-Window:]
	}
	cpu, rps := make([]float64, 0, len(history)+1), make([]float64, 0, len(history)+1)
	for _, v := range history {
		cpu = append(cpu, v.CPU)
		rps = append(rps, v.RPS)
	}
	result := Result{Metric: m, CPU: calculate(cpu, m.CPU), RPS: calculate(rps, m.RPS)}
	// Retain one extra observation so the latest result can be recomputed.
	next := append(append([]Metric(nil), history...), m)
	result.WindowSize = min(Window, len(next))
	return State{History: next, Latest: result}
}

func Recompute(s State) Result {
	if len(s.History) == 0 {
		return Result{}
	}
	n := len(s.History) - 1
	return Apply(State{History: s.History[:n]}, s.History[n]).Latest
}
