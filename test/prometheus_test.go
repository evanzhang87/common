package test

import (
	"bytes"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"testing"
)

func TestParsePrometheus2(t *testing.T) {
	input := `
# HELP http_request_duration_seconds_count
# TYPE http_request_duration_seconds_count summary
http_request_duration_seconds_count{quantile="0.8"} 0
http_request_duration_seconds_count{quantile="0.9"} 0
http_request_duration_seconds_count{quantile="0.99"} 0
http_request_duration_seconds_count{quantile="0.999"} 0
http_request_duration_seconds_count{quantile="0.9999"} 0
http_request_duration_seconds_count{quantile="1"} 0
http_request_duration_seconds_count{quantile="avg"} 1
http_request_duration_seconds_count_sum 0
http_request_duration_seconds_count_count 7040
`
	var parser = expfmt.NewTextParser(model.LegacyValidation)
	mf, err := parser.TextToMetricFamilies(bytes.NewReader([]byte(input)))
	if err != nil {
		t.Logf("prom parser error: %v", err.Error())
		if len(mf) != 0 {
			t.Logf("get prom metrics left: %d", len(mf))
		} else {
			return
		}
	}

	for k, m := range mf {
		t.Logf(k)
		for _, mt := range m.Metric {
			t.Log(mt.String(), mt.Gauge.String(), mt.Summary.String())
		}
	}
}
