package tailnative

import (
	"strings"
	"testing"
)

type testMetric func() TextMetrics

func (m testMetric) MeasureText(string, float64, int, bool, float64) TextMetrics { return m() }

func TestMeasurerSwitchRetiresInFlightMetrics(t *testing.T) {
	defer SetTextMeasurer(nil)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	SetTextMeasurer(testMetric(func() TextMetrics { close(entered); <-release; return TextMetrics{Width: 10} }))
	read := func() float64 { return MeasureText("label", 12, 400, false, 80).Width }
	go func() { defer close(done); read() }()
	<-entered
	SetTextMeasurer(testMetric(func() TextMetrics { return TextMetrics{Width: 20} }))
	if read() != 20 {
		t.Fatal("new measurer not used")
	}
	close(release)
	<-done
	if got := read(); got != 20 {
		t.Fatalf("retired measurer overwrote current width: %v", got)
	}
}

func TestUnavailableMeasurementRetries(t *testing.T) {
	defer SetTextMeasurer(nil)
	for _, text := range []string{"短文", strings.Repeat("a", measureMaxTextLen+1)} {
		calls := 0
		want := TextMetrics{Width: 32, Height: 48}
		SetTextMeasurer(testMetric(func() TextMetrics {
			calls++
			if calls == 1 {
				return TextMetrics{}
			}
			return want
		}))
		read := func() TextMetrics { return MeasureText(text, 14, 400, false, 80) }
		if got := read(); got != heuristicMeasureText(text, 14, 400, false, 80) {
			t.Errorf("fallback for %d bytes: %v", len(text), got)
		}
		if got := read(); got != want {
			t.Errorf("retry for %d bytes: %v", len(text), got)
		}
	}
}
