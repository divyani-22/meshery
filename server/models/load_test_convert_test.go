package models

import (
	"encoding/json"
	"testing"
	"time"

	"fortio.org/fortio/periodic"
	"fortio.org/fortio/stats"
	"github.com/meshery/meshkit/logger"
	"github.com/stretchr/testify/require"
)

// storedResult builds a result map the way Meshery persists it: a fortio
// runner result marshalled to JSON and decoded back into a generic map.
func storedResult(t *testing.T, runType string) map[string]interface{} {
	t.Helper()
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rr := periodic.RunnerResults{
		RunType:        runType,
		StartTime:      start,
		ActualDuration: 10 * time.Second,
		ActualQPS:      42.5,
		DurationHistogram: &stats.HistogramData{
			Min: 0.001,
			Max: 0.009,
			Avg: 0.004,
			Percentiles: []stats.Percentile{
				{Percentile: 50, Value: 0.003},
				{Percentile: 90, Value: 0.007},
				{Percentile: 99, Value: 0.0085},
			},
		},
	}
	b, err := json.Marshal(rr)
	require.NoError(t, err)
	out := map[string]interface{}{}
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}

func TestMesheryResultConvertToSpec(t *testing.T) {
	log, err := logger.New("test", logger.Options{})
	require.NoError(t, err)

	for _, runType := range []string{
		"HTTP",
		"GRPC Ping",
		"GRPC Ping Delay=1s",
		"GRPC Health for ''",
		"Custom GRPC Method helloworld.Greeter/SayHello and Payload {}",
	} {
		t.Run(runType, func(t *testing.T) {
			m := &MesheryResult{Result: storedResult(t, runType)}

			spec, err := m.ConvertToSpec(log)
			require.NoError(t, err)
			require.NotNil(t, spec)

			start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			require.True(t, spec.StartTime.Equal(start), "start time: %v", spec.StartTime)
			require.True(t, spec.EndTime.Equal(start.Add(10*time.Second)), "end time: %v", spec.EndTime)
			require.InDelta(t, 42.5, spec.ActualQPS, 1e-9)
			require.InDelta(t, 0.001, spec.Latencies.Min, 1e-9)
			require.InDelta(t, 0.009, spec.Latencies.Max, 1e-9)
			require.InDelta(t, 0.004, spec.Latencies.Average, 1e-9)
			require.InDelta(t, 0.003, spec.Latencies.P50, 1e-9)
			require.InDelta(t, 0.007, spec.Latencies.P90, 1e-9)
			require.InDelta(t, 0.0085, spec.Latencies.P99, 1e-9)
		})
	}
}

func TestMesheryResultConvertToSpecRejectsUnknownRunType(t *testing.T) {
	log, err := logger.New("test", logger.Options{})
	require.NoError(t, err)

	cases := map[string]map[string]interface{}{
		"unknown run type": {"RunType": "TCP"},
		"missing run type": {},
		"non-string":       {"RunType": 7},
	}
	for name, result := range cases {
		t.Run(name, func(t *testing.T) {
			m := &MesheryResult{Result: result}
			var spec *PerformanceSpec
			require.NotPanics(t, func() { spec, err = m.ConvertToSpec(log) })
			require.Error(t, err)
			require.Nil(t, spec)
		})
	}
}
