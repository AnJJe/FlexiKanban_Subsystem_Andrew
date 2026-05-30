package metrics

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
)

func TestNewServiceMetricsInitializesDashboardSeries(t *testing.T) {
	metrics := NewServiceMetrics()
	families, err := metrics.registry.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}

	cases := []struct {
		name   string
		labels map[string]string
	}{
		{
			name:   namespace + "_websocket_connections",
			labels: map[string]string{"chat_type": "project"},
		},
		{
			name:   namespace + "_websocket_connections",
			labels: map[string]string{"chat_type": "kanban"},
		},
		{
			name:   namespace + "_chat_token_validations_total",
			labels: map[string]string{"result": "success"},
		},
		{
			name:   namespace + "_chat_token_validations_total",
			labels: map[string]string{"result": "token_missing"},
		},
		{
			name:   namespace + "_safe_mode_refresh_total",
			labels: map[string]string{"chat_type": "user", "result": "changed"},
		},
		{
			name:   namespace + "_websocket_events_sent_total",
			labels: map[string]string{"chat_type": "task", "event_type": "message.created", "result": "sent"},
		},
		{
			name:   namespace + "_websocket_events_sent_total",
			labels: map[string]string{"chat_type": "project", "event_type": "user.profile.updated", "result": "dropped"},
		},
	}

	for _, tc := range cases {
		if !hasMetricLabels(families, tc.name, tc.labels) {
			t.Fatalf("metric series not initialized: %s %+v", tc.name, tc.labels)
		}
	}
}

func hasMetricLabels(families []*dto.MetricFamily, name string, labels map[string]string) bool {
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		for _, metric := range family.GetMetric() {
			if labelsMatch(metric.GetLabel(), labels) {
				return true
			}
		}
	}
	return false
}

func labelsMatch(pairs []*dto.LabelPair, expected map[string]string) bool {
	if len(pairs) != len(expected) {
		return false
	}
	for _, pair := range pairs {
		if expected[pair.GetName()] != pair.GetValue() {
			return false
		}
	}
	return true
}
