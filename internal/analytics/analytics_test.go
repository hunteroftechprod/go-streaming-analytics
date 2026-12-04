package analytics

import (
	"math"
	"math/rand"
	"testing"
)

func TestWindow(t *testing.T) {
	var s State
	for i := 0; i < 50; i++ {
		s = Apply(s, Metric{CPU: 40, RPS: 500})
	}
	if s.Latest.RPS.Ready {
		t.Fatal("premature readiness")
	}
	s = Apply(s, Metric{CPU: 40, RPS: 1000})
	if !s.Latest.RPS.Anomaly || s.Latest.RPS.Mean != 510 || s.Latest.RPS.Forecast != 500 {
		t.Fatalf("%+v", s.Latest)
	}
	if Recompute(s) != s.Latest {
		t.Fatal("cache mismatch")
	}
}
func TestSynthetic(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	var s State
	var errors float64
	var n, tp, fp, tn, fn int
	for i := 0; i < 5050; i++ {
		normal := 500 + rng.NormFloat64()*8
		anomaly := i >= 50 && i%100 == 0
		value := normal
		if anomaly {
			value += 150
		}
		s = Apply(s, Metric{CPU: 40, RPS: value})
		if i < 50 {
			continue
		}
		n++
		errors += math.Abs(s.Latest.RPS.Forecast-value) / value
		switch {
		case anomaly && s.Latest.RPS.Anomaly:
			tp++
		case anomaly:
			fn++
		case s.Latest.RPS.Anomaly:
			fp++
		default:
			tn++
		}
	}
	accuracy := 100 * (1 - errors/float64(n))
	fpr := 100 * float64(fp) / float64(fp+tn)
	recall := 100 * float64(tp) / float64(tp+fn)
	t.Logf("seed=42 n=%d TP=%d FP=%d TN=%d FN=%d forecast_accuracy=%.2f%% FPR=%.2f%% recall=%.2f%%", n, tp, fp, tn, fn, accuracy, fpr, recall)
	if accuracy <= 70 || fpr >= 10 || recall <= 70 {
		t.Fatal("quality gate failed")
	}
}
