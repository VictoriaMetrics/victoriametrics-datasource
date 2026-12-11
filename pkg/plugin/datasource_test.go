package plugin

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/klauspost/compress/snappy"
	"github.com/klauspost/compress/zstd"
)

func TestDatasourceQueryRequest(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatalf("should not be called")
	})
	c := -1
	mux.HandleFunc("/api/v1/query", func(w http.ResponseWriter, _ *http.Request) {
		c++

		switch c {
		case 0:
			w.WriteHeader(500)
			_, err := w.Write([]byte("some error from backend"))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 1:
			_, err := w.Write([]byte("[]"))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 2:
			_, err := w.Write([]byte(`{"status":"error", "errorType":"type:", "error":"some error msg"}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 3:
			_, err := w.Write([]byte(`{"status":"unknown"}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 4:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"matrix"}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 5:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"__name__":"ingress_nginx_request_qps","status":"100"},"values":[[1670324477.542,"1"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"500"},"values":[[1670324477.542,"2"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"200"},"values":[[1670324477.542,"3"]]}]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 6:
			_, err := w.Write([]byte(`{"status":"success","isPartial":true,"data":{"resultType":"scalar","result":[1583786142, "1"]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 7:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"__name__":"ingress_nginx_request_qps","status":"100"},"values":[[1670324477.542,"1"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"500"},"values":[[1670324477.542,"2"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"200"},"values":[[1670324477.542,"3"]]}]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 8:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"__name__":"ingress_nginx_request_qps","status":"100"},"values":[[1670324477.542,"1"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"500"},"values":[[1670324477.542,"2"]]}, {"metric":{"__name__":"ingress_nginx_request_qps","status":"200"},"values":[[1670324477.542,"3"]]}]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	ds := NewDatasource()
	pluginCtx := backend.PluginContext{
		DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
			URL:      srv.URL,
			JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":""}`),
		},
	}

	expErr := func(ctx context.Context, err string) {
		rsp, gotErr := ds.QueryData(ctx, &backend.QueryDataRequest{
			PluginContext: pluginCtx,
			Queries: []backend.DataQuery{
				{
					RefID:     "A",
					QueryType: instantQueryPath,
					JSON: []byte(`{
									"refId": "A",
									"instant": true,
									"range": false,
									"interval": "10s",
									"intervalMs": 10000,
									"timeInterval": "",
									"expr": "sum(vm_http_request_total)",
									"legendFormat": "__auto"
								  }`),
				},
			},
		})
		response := rsp.Responses["A"]

		if response.Error == nil {
			t.Fatalf("expected %v got nil", err)
		}

		if !strings.Contains(response.Error.Error(), err) {
			t.Fatalf("expected err %q; got %q", err, gotErr)
		}
	}

	expErr(ctx, "got unexpected response status code: 500")                                                           // 0 (non-200 with body is not included in the error)
	expErr(ctx, "failed to decode body response: json: cannot unmarshal array into Go value of type plugin.Response") // 1
	expErr(ctx, "ERROR: type:, some error msg")                                                                       // 2
	expErr(ctx, "failed to prepare data from response: unknown result type \"\"")                                     // 3
	expErr(ctx, "failed to prepare data from response: failed to decode matrix result: unexpected end of JSON input") // 4

	// 5
	queryJSON := []byte(`{
							"refId": "A",
							"instant": true,
							"range": false,
							"interval": "10s",
							"intervalMs": 10000,
							"timeInterval": "",
							"expr": "sum(ingress_nginx_request_qps)",
							"legendFormat": "__auto"
						 }`)
	var q Query
	if err := json.Unmarshal(queryJSON, &q); err != nil {
		t.Fatalf("error parse query %s", err)
	}
	rsp, gotErr := ds.QueryData(ctx, &backend.QueryDataRequest{
		PluginContext: pluginCtx,
		Queries: []backend.DataQuery{
			{
				RefID:     "A",
				QueryType: rangeQueryPath,
				JSON:      queryJSON,
			},
		},
	})
	if gotErr != nil {
		t.Fatalf("unexpected %s", gotErr)
	}

	response := rsp.Responses["A"]
	if len(response.Frames) != 3 {
		t.Fatalf("expected 2 metrics got %d in %+v", len(response.Frames), response.Frames)
	}

	expected := []*data.Frame{
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "100"}, []float64{1}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "500"}, []float64{2}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "200"}, []float64{3}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
	}

	for j := range expected {
		q.addMetadataToMultiFrame(expected[j])
		q.addIntervalToFrame(expected[j])
	}
	for i := range response.Frames {
		q.addMetadataToMultiFrame(response.Frames[i])
	}

	for i, frame := range response.Frames {
		d, err := frame.MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal response frames %s", err)
		}
		exd, err := expected[i].MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal expected frames %s", err)
		}

		if !bytes.Equal(d, exd) {
			t.Fatalf("unexpected metric %s want %s", d, exd)
		}
	}

	// 6
	queryJSON = []byte(`{
							"refId": "A",
							"instant": true,
							"range": false,
							"interval": "10s",
							"intervalMs": 10000,
							"timeInterval": "",
							"expr": "sum(ingress_nginx_request_qps)",
							"legendFormat": "__auto"
						}`)

	if err := json.Unmarshal(queryJSON, &q); err != nil {
		t.Fatalf("error parse query %s", err)
	}
	rsp, gotErr = ds.QueryData(ctx, &backend.QueryDataRequest{
		PluginContext: pluginCtx,
		Queries: []backend.DataQuery{
			{
				RefID:     "A",
				QueryType: instantQueryPath,
				JSON:      queryJSON,
			},
		},
	})
	if gotErr != nil {
		t.Fatalf("unexpected %s", gotErr)
	}

	expected = []*data.Frame{
		data.NewFrame("",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1583786142, 0)}),
			data.NewField(data.TimeSeriesValueFieldName, nil, []float64{1}),
		).SetMeta(&data.FrameMeta{
			Type:        data.FrameTypeNumericMulti,
			TypeVersion: data.FrameTypeVersion{0, 1},
			Custom:      &CustomMeta{ResultType: scalar},
			Notices: []data.Notice{{
				Severity: data.NoticeSeverityWarning,
				Text:     partialResponseWarning,
			}},
		}),
	}

	response = rsp.Responses["A"]

	for j := range expected {
		q.addMetadataToMultiFrame(expected[j])
		q.addIntervalToFrame(expected[j])
	}
	for i := range response.Frames {
		q.addMetadataToMultiFrame(response.Frames[i])
	}

	for i, frame := range response.Frames {
		d, err := frame.MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal response frames %s", err)
		}
		exd, err := expected[i].MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal expected frames %s", err)
		}

		if !bytes.Equal(d, exd) {
			t.Fatalf("unexpected metric %s want %s", d, exd)
		}
	}

	// 7 - test time field config with intervalMs
	queryJSON = []byte(`{
							"refId": "A",
							"instant": true,
							"range": false,
							"intervalMs": 7777,
							"timeInterval": "",
							"expr": "sum(ingress_nginx_request_qps)",
							"legendFormat": "__auto"
						 }`)

	if err := json.Unmarshal(queryJSON, &q); err != nil {
		t.Fatalf("error parse query %s", err)
	}
	rsp, gotErr = ds.QueryData(ctx, &backend.QueryDataRequest{
		PluginContext: pluginCtx,
		Queries: []backend.DataQuery{
			{
				RefID:     "A",
				QueryType: rangeQueryPath,
				JSON:      queryJSON,
			},
		},
	})
	if gotErr != nil {
		t.Fatalf("unexpected %s", gotErr)
	}

	response = rsp.Responses["A"]
	if len(response.Frames) != 3 {
		t.Fatalf("expected 2 metrics got %d in %+v", len(response.Frames), response.Frames)
	}

	expected = []*data.Frame{
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 300000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "100"}, []float64{1}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 300000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "500"}, []float64{2}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 300000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "200"}, []float64{3}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
	}

	for j := range expected {
		q.addMetadataToMultiFrame(expected[j])
	}
	for i := range response.Frames {
		q.addMetadataToMultiFrame(response.Frames[i])
	}

	for i, frame := range response.Frames {
		d, err := frame.MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal response frames %s", err)
		}
		exd, err := expected[i].MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal expected frames %s", err)
		}

		if !bytes.Equal(d, exd) {
			t.Fatalf("unexpected metric %s want %s", d, exd)
		}
	}

	// 8 - test time field config with interval 10s
	queryJSON = []byte(`{
							"refId": "A",
							"instant": true,
							"range": false,
							"interval": "10s",
							"intervalMs": 7777,
							"timeInterval": "",
							"expr": "sum(ingress_nginx_request_qps)",
							"legendFormat": "__auto"
						 }`)

	if err := json.Unmarshal(queryJSON, &q); err != nil {
		t.Fatalf("error parse query %s", err)
	}
	rsp, gotErr = ds.QueryData(ctx, &backend.QueryDataRequest{
		PluginContext: pluginCtx,
		Queries: []backend.DataQuery{
			{
				RefID:     "A",
				QueryType: rangeQueryPath,
				JSON:      queryJSON,
			},
		},
	})
	if gotErr != nil {
		t.Fatalf("unexpected %s", gotErr)
	}

	response = rsp.Responses["A"]
	if len(response.Frames) != 3 {
		t.Fatalf("expected 2 metrics got %d in %+v", len(response.Frames), response.Frames)
	}

	expected = []*data.Frame{
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 10 * 1000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "100"}, []float64{1}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 10 * 1000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "500"}, []float64{2}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
		data.NewFrame("sum(ingress_nginx_request_qps)",
			data.NewField(data.TimeSeriesTimeFieldName, nil, []time.Time{time.Unix(1670324477, 542*1e6)}).SetConfig(&data.FieldConfig{Interval: 10 * 1000}),
			data.NewField(data.TimeSeriesValueFieldName, data.Labels{"__name__": "ingress_nginx_request_qps", "status": "200"}, []float64{3}),
		).SetMeta(&data.FrameMeta{Type: data.FrameTypeTimeSeriesMulti, TypeVersion: data.FrameTypeVersion{0, 1}, Custom: &CustomMeta{ResultType: matrix}}),
	}

	for j := range expected {
		q.addMetadataToMultiFrame(expected[j])
	}
	for i := range response.Frames {
		q.addMetadataToMultiFrame(response.Frames[i])
	}

	for i, frame := range response.Frames {
		d, err := frame.MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal response frames %s", err)
		}
		exd, err := expected[i].MarshalJSON()
		if err != nil {
			t.Fatalf("error marshal expected frames %s", err)
		}

		if !bytes.Equal(d, exd) {
			t.Fatalf("unexpected metric %s want %s", d, exd)
		}
	}
}

func TestDatasourceQueryRequestWithRetry(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatalf("should not be called")
	})
	c := -1
	mux.HandleFunc("/api/v1/query", func(w http.ResponseWriter, _ *http.Request) {
		c++
		switch c {
		case 0:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"scalar","result":[1583786142, "1"]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 1:
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		case 2:
			_, err := w.Write([]byte(`{"status":"success","data":{"resultType":"scalar","result":[1583786142, "2"]}}`))
			if err != nil {
				t.Fatalf("error write response: %s", err)
			}
		case 3:
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		case 4:
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	ds := NewDatasource()
	pluginCtx := backend.PluginContext{
		DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
			URL:      srv.URL,
			JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":""}`),
		},
	}

	expErr := func(err string) {
		rsp, gotErr := ds.QueryData(ctx, &backend.QueryDataRequest{
			PluginContext: pluginCtx,
			Queries: []backend.DataQuery{
				{
					RefID:     "A",
					QueryType: instantQueryPath,
					JSON: []byte(`{
    "refId": "A",
    "instant": true,
    "range": false,
    "interval": "10s",
    "intervalMs": 10000,
    "timeInterval": "",
    "expr": "sum(vm_http_request_total)",
    "legendFormat": "__auto"
}`),
				},
			},
		})

		response := rsp.Responses["A"]

		if response.Error == nil {
			t.Fatalf("expected %v got nil", err)
		}

		if !strings.Contains(response.Error.Error(), err) {
			t.Fatalf("expected err %q; got %q", err, gotErr)
		}
	}

	expValue := func(v float64) {
		rsp, gotErr := ds.QueryData(ctx, &backend.QueryDataRequest{
			PluginContext: pluginCtx,
			Queries: []backend.DataQuery{
				{
					RefID:     "A",
					QueryType: instantQueryPath,
					JSON: []byte(`{
    "refId": "A",
    "instant": true,
    "range": false,
    "interval": "10s",
    "intervalMs": 10000,
    "timeInterval": "",
    "expr": "sum(vm_http_request_total)",
    "legendFormat": "__auto"
}`),
				},
			},
		})

		response := rsp.Responses["A"]
		if gotErr != nil {
			t.Fatalf("unexpected %s", gotErr)
		}
		if response.Error != nil {
			t.Fatalf("unexpected error: %s", response.Error.Error())
		}
		if len(response.Frames) != 1 {
			t.Fatalf("expected 1 frame got %d", len(response.Frames))
		}
		for _, frame := range response.Frames {
			if len(frame.Fields) != 2 {
				t.Fatalf("expected 2 fields got %d", len(frame.Fields))
			}
			if frame.Fields[1].At(0) != v {
				t.Fatalf("unexpected value %v", frame.Fields[1].At(0))
			}
		}
	}

	expValue(1)   // 0
	expValue(2)   // 1 - fail, 2 - retry
	expErr("EOF") // 3, 4 - retries
}

func TestDatasource_checkAlertingRequest(t *testing.T) {
	type opts struct {
		headers map[string]string
		want    bool
		wantErr bool
	}
	f := func(opts opts) {
		t.Helper()
		got, err := checkAlertingRequest(opts.headers)
		if (err != nil) != opts.wantErr {
			t.Errorf("checkAlertingRequest() error = %v, wantErr %v", err, opts.wantErr)
			return
		}
		if got != opts.want {
			t.Errorf("checkAlertingRequest() got = %v, want %v", got, opts.want)
		}
	}

	// no alerting header
	o := opts{
		headers: map[string]string{},
	}
	f(o)

	// alerting header
	o = opts{
		headers: map[string]string{"FromAlert": "true"},
		want:    true,
	}
	f(o)

	// invalid alerting header
	o = opts{
		headers: map[string]string{"FromAlert": "invalid"},
		wantErr: true,
	}
	f(o)

	// false alerting header
	o = opts{
		headers: map[string]string{"FromAlert": "false"},
	}
	f(o)

	// irrelevant header
	o = opts{
		headers: map[string]string{"SomeOtherHeader": "true"},
	}
	f(o)
}

func TestDatasourceQueryDataRace(t *testing.T) {
	ctx := context.Background()
	ds := NewDatasource()
	pluginCtx := backend.PluginContext{
		DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
			URL:      "http://localhost", // Use a valid test server if needed
			JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":""}`),
		},
	}

	var queries []backend.DataQuery
	for i := 0; i < 20; i++ {
		queries = append(queries, backend.DataQuery{
			RefID:     fmt.Sprintf("A%d", i),
			QueryType: instantQueryPath,
			JSON:      []byte(`{"refId":"A","instant":true,"range":false,"expr":"sum(vm_http_request_total)"}`),
		})
	}

	_, err := ds.QueryData(ctx, &backend.QueryDataRequest{
		PluginContext: pluginCtx,
		Queries:       queries,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewURL(t *testing.T) {
	tests := []struct {
		name      string
		urlStr    string
		path      string
		root      bool
		expected  string
		expectErr bool
	}{
		{
			name:      "valid URL with path joining",
			urlStr:    "http://example.com/base",
			path:      "api/v1/resource",
			root:      false,
			expected:  "http://example.com/base/api/v1/resource",
			expectErr: false,
		},
		{
			name:      "empty URL string",
			urlStr:    "",
			path:      "api/v1/resource",
			root:      false,
			expected:  "",
			expectErr: true,
		},
		{
			name:      "invalid URL string",
			urlStr:    ":invalid-url",
			path:      "api/v1/resource",
			root:      false,
			expected:  "",
			expectErr: true,
		},
		{
			name:      "valid URL with root slicing",
			urlStr:    "http://example.com/base/select/prometheus?param=value",
			path:      "api/v1/resource",
			root:      true,
			expected:  "http://example.com/base/api/v1/resource?param=value",
			expectErr: false,
		},
		{
			name:      "valid URL without root slicing",
			urlStr:    "http://example.com/base/select?param=value",
			path:      "api/v1/resource",
			root:      false,
			expected:  "http://example.com/base/select/api/v1/resource?param=value",
			expectErr: false,
		},
		{
			name:      "valid URL with trailing slash in base",
			urlStr:    "http://example.com/base/",
			path:      "api/v1/resource",
			root:      false,
			expected:  "http://example.com/base/api/v1/resource",
			expectErr: false,
		},
		{
			name:      "valid URL with empty path",
			urlStr:    "http://example.com/base",
			path:      "",
			root:      false,
			expected:  "http://example.com/base",
			expectErr: false,
		},
		{
			name:      "valid root slicing without select path",
			urlStr:    "http://example.com/base/somepath",
			path:      "api/v1/resource",
			root:      true,
			expected:  "http://example.com/base/somepath/api/v1/resource",
			expectErr: false,
		},
		{
			name:      "valid root slicing for single url",
			urlStr:    "http://localhost:8428/",
			path:      "/-/healthy",
			root:      true,
			expected:  "http://localhost:8428/-/healthy",
			expectErr: false,
		},
		{
			name:      "valid root slicing for cluster url with auth",
			urlStr:    "http://localhost:8427/select/0/prometheus",
			path:      "/-/healthy",
			root:      true,
			expected:  "http://localhost:8427/-/healthy",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newURL(tt.urlStr, tt.path, tt.root)
			if (err != nil) != tt.expectErr {
				t.Errorf("newURL() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if err == nil && got.String() != tt.expected {
				t.Errorf("newURL() got = %v, expected %v", got.String(), tt.expected)
			}
		})
	}
}

func TestVMAPIQuery_ContentEncoding(t *testing.T) {
	expectedJSON := `{"status":"success","data":{"resultType":"vector","result":[]}}`

	gzipCompress := func(data []byte) []byte {
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			t.Fatalf("failed to write gzip data: %s", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("failed to close gzip writer: %s", err)
		}
		return buf.Bytes()
	}

	deflateCompress := func(data []byte) []byte {
		var buf bytes.Buffer
		w, err := flate.NewWriter(&buf, flate.DefaultCompression)
		if err != nil {
			t.Fatalf("failed to create deflate writer: %s", err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatalf("failed to write deflate data: %s", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("failed to close deflate writer: %s", err)
		}
		return buf.Bytes()
	}

	zstdCompress := func(data []byte) []byte {
		var buf bytes.Buffer
		w, err := zstd.NewWriter(&buf)
		if err != nil {
			t.Fatalf("failed to create zstd writer: %s", err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatalf("failed to write zstd data: %s", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("failed to close zstd writer: %s", err)
		}
		return buf.Bytes()
	}

	deflateDecompress := func(data []byte) ([]byte, error) {
		r := flate.NewReader(bytes.NewReader(data))
		defer r.Close()
		return io.ReadAll(r)
	}

	zstdDecompress := func(data []byte) ([]byte, error) {
		r, err := zstd.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("failed to create zstd reader: %w", err)
		}
		defer r.Close()
		return io.ReadAll(r)
	}

	snappyCompress := func(data []byte) []byte {
		return snappy.Encode(nil, data)
	}

	snappyDecompress := func(data []byte) ([]byte, error) {
		return snappy.Decode(nil, data)
	}

	tests := []struct {
		name string
		// contentEncoding is the Content-Encoding the upstream VM server sets on its response.
		contentEncoding string
		compressBody    func([]byte) []byte
		decompressBody  func([]byte) ([]byte, error)
		// expectedEncoding is the Content-Encoding we expect the handler to proxy to the client.
		// For gzip this is "" because Go's http.Transport transparently decodes gzip responses
		// and strips the Content-Encoding header before the handler sees it.
		expectedEncoding string
	}{
		{
			name:             "no encoding",
			contentEncoding:  "",
			compressBody:     nil,
			decompressBody:   nil,
			expectedEncoding: "",
		},
		{
			name:             "gzip",
			contentEncoding:  "gzip",
			compressBody:     gzipCompress,
			decompressBody:   nil, // Go http.Transport already decompresses gzip
			expectedEncoding: "",  // Transport strips the header
		},
		{
			name:             "deflate",
			contentEncoding:  "deflate",
			compressBody:     deflateCompress,
			decompressBody:   deflateDecompress,
			expectedEncoding: "deflate",
		},
		{
			name:             "zstd",
			contentEncoding:  "zstd",
			compressBody:     zstdCompress,
			decompressBody:   zstdDecompress,
			expectedEncoding: "zstd",
		},
		{
			name:             "snappy",
			contentEncoding:  "snappy",
			compressBody:     snappyCompress,
			decompressBody:   snappyDecompress,
			expectedEncoding: "snappy",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Create mock upstream VM server that returns compressed response
			mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				body := []byte(expectedJSON)
				if tc.compressBody != nil {
					body = tc.compressBody(body)
				}
				if tc.contentEncoding != "" {
					w.Header().Set("Content-Encoding", tc.contentEncoding)
				}
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write(body); err != nil {
					t.Errorf("failed to write mock response: %s", err)
				}
			}))
			defer mockSrv.Close()

			ds := NewDatasource()
			pluginCtx := backend.PluginContext{
				DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
					URL:      mockSrv.URL,
					JSONData: []byte(`{"httpMethod":"GET","customQueryParameters":""}`),
				},
			}

			ctx := backend.WithPluginContext(context.Background(), pluginCtx)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/labels", nil)
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			ds.VMAPIQuery(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
			}

			// Verify Content-Encoding header is proxied correctly
			gotEncoding := rr.Header().Get("Content-Encoding")
			if gotEncoding != tc.expectedEncoding {
				t.Fatalf("expected Content-Encoding %q, got %q", tc.expectedEncoding, gotEncoding)
			}

			// Decompress the response body (as a client would) and verify it matches the original JSON
			responseBody := rr.Body.Bytes()
			if tc.decompressBody != nil {
				decompressed, err := tc.decompressBody(responseBody)
				if err != nil {
					t.Fatalf("failed to decompress response body: %s", err)
				}
				responseBody = decompressed
			}

			if string(responseBody) != expectedJSON {
				t.Fatalf("expected body:\n%s\ngot:\n%s", expectedJSON, string(responseBody))
			}
		})
	}
}

func TestCheckHealth(t *testing.T) {
	t.Run("returns OK when backend responds with 200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/query" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if r.URL.Query().Get("query") != "1" {
				t.Errorf("unexpected query param: %s", r.URL.Query().Get("query"))
			}
			if r.URL.Query().Get("time") == "" {
				t.Errorf("expected time param to be set")
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        srv.URL,
			httpClient: srv.Client(),
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodGet},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusOk {
			t.Errorf("expected HealthStatusOk, got %v", result.Status)
		}
	})

	t.Run("returns error when backend responds with non-200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        srv.URL,
			httpClient: srv.Client(),
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodGet},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusError {
			t.Errorf("expected HealthStatusError, got %v", result.Status)
		}
	})

	t.Run("returns error when server is unreachable", func(t *testing.T) {
		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        "http://127.0.0.1:1",
			httpClient: &http.Client{Timeout: 1 * time.Second},
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodGet},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusError {
			t.Errorf("expected HealthStatusError, got %v", result.Status)
		}
	})

	t.Run("preserves /select/ prefix in URL for cluster setup", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/select/0/prometheus/api/v1/query" {
				t.Errorf("unexpected path: %s, expected /select/0/prometheus/api/v1/query", r.URL.Path)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        srv.URL + "/select/0/prometheus",
			httpClient: srv.Client(),
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodGet},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusOk {
			t.Errorf("expected HealthStatusOk, got %v", result.Status)
		}
	})

	t.Run("uses configured HTTP method", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        srv.URL,
			httpClient: srv.Client(),
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodPost},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusOk {
			t.Errorf("expected HealthStatusOk, got %v", result.Status)
		}
	})

	t.Run("returns error when URL is empty", func(t *testing.T) {
		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        "",
			httpClient: &http.Client{},
			settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodGet},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusError {
			t.Errorf("expected HealthStatusError, got %v", result.Status)
		}
	})

	t.Run("falls back to GET when HTTPMethod is empty", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		ds := &Datasource{logger: log.DefaultLogger}
		di := &DatasourceInstance{
			url:        srv.URL,
			httpClient: srv.Client(),
			settings:   DataSourceInstanceSettings{HTTPMethod: ""},
		}

		ctx := context.Background()
		result, err := ds.checkHealthWithInstance(ctx, di)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Status != backend.HealthStatusOk {
			t.Errorf("expected HealthStatusOk, got %v", result.Status)
		}
	})
}

func TestDatasourceInstance_query_HTTPMethod(t *testing.T) {
	const okResponse = `{"status":"success","data":{"resultType":"scalar","result":[1583786142, "1"]}}`
	queryJSON := []byte(`{"refId":"A","instant":true,"range":false,"expr":"up","legendFormat":"__auto"}`)
	timeRange := backend.TimeRange{
		From: time.Unix(1700000000, 0),
		To:   time.Unix(1700000600, 0),
	}

	newInstance := func(srv *httptest.Server, method string) *DatasourceInstance {
		return &DatasourceInstance{
			url:         srv.URL + "/select/0/prometheus?from_url=1",
			httpClient:  srv.Client(),
			logger:      log.DefaultLogger,
			queryParams: url.Values{"nocache": {"1"}},
			settings:    DataSourceInstanceSettings{HTTPMethod: method},
		}
	}

	t.Run("POST sends the query params in a form body and keeps the datasource params in the URL", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if r.URL.Path != "/select/0/prometheus/api/v1/query" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if r.URL.RawQuery != "from_url=1&nocache=1" {
				t.Errorf("expected the datasource params in the query string, got %q", r.URL.RawQuery)
			}
			if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
				t.Errorf("unexpected Content-Type: %q", ct)
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("failed to parse form: %s", err)
			}
			for _, k := range []string{"query", "time", "step"} {
				if r.PostForm.Get(k) == "" {
					t.Errorf("expected %q in the request body, body form: %v", k, r.PostForm)
				}
			}
			for _, k := range []string{"nocache", "from_url"} {
				if r.PostForm.Get(k) != "" {
					t.Errorf("expected %q to stay out of the request body, body form: %v", k, r.PostForm)
				}
			}
			if got := r.PostForm.Get("query"); got != "up" {
				t.Errorf("unexpected query in body: %q", got)
			}
			_, _ = w.Write([]byte(okResponse))
		}))
		defer srv.Close()

		resp := newInstance(srv, http.MethodPost).query(context.Background(), backend.DataQuery{RefID: "A", JSON: queryJSON, TimeRange: timeRange}, false)
		if resp.Error != nil {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
	})

	t.Run("GET sends every param in the URL query string", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}
			q := r.URL.Query()
			for _, k := range []string{"query", "time", "step", "nocache", "from_url"} {
				if q.Get(k) == "" {
					t.Errorf("expected %q in the query string, got %q", k, r.URL.RawQuery)
				}
			}
			if body, _ := io.ReadAll(r.Body); len(body) != 0 {
				t.Errorf("expected empty body, got %q", body)
			}
			_, _ = w.Write([]byte(okResponse))
		}))
		defer srv.Close()

		resp := newInstance(srv, http.MethodGet).query(context.Background(), backend.DataQuery{RefID: "A", JSON: queryJSON, TimeRange: timeRange}, false)
		if resp.Error != nil {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
	})

	t.Run("POST retry after a dropped connection resends the body", func(t *testing.T) {
		attempts := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if attempts == 1 {
				conn, _, _ := w.(http.Hijacker).Hijack()
				_ = conn.Close()
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("failed to parse form: %s", err)
			}
			if got := r.PostForm.Get("query"); got != "up" {
				t.Errorf("retry lost the body: query=%q", got)
			}
			_, _ = w.Write([]byte(okResponse))
		}))
		defer srv.Close()

		resp := newInstance(srv, http.MethodPost).query(context.Background(), backend.DataQuery{RefID: "A", JSON: queryJSON, TimeRange: timeRange}, false)
		if resp.Error != nil {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		if attempts != 2 {
			t.Errorf("expected 2 attempts, got %d", attempts)
		}
	})
}

func TestCheckHealth_POSTSendsParamsInBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.RawQuery != "from_url=1" {
			t.Errorf("expected the datasource params in the query string, got %q", r.URL.RawQuery)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected Content-Type: %q", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("failed to parse form: %s", err)
		}
		if got := r.PostForm.Get("query"); got != "1" {
			t.Errorf("unexpected query in body: %q", got)
		}
		if r.PostForm.Get("time") == "" {
			t.Errorf("expected time in body")
		}
		if r.PostForm.Get("from_url") != "" {
			t.Errorf("expected from_url to stay out of the request body")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ds := &Datasource{logger: log.DefaultLogger}
	di := &DatasourceInstance{
		url:        srv.URL + "?from_url=1",
		httpClient: srv.Client(),
		settings:   DataSourceInstanceSettings{HTTPMethod: http.MethodPost},
	}
	result, err := ds.checkHealthWithInstance(context.Background(), di)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != backend.HealthStatusOk {
		t.Errorf("expected HealthStatusOk, got %v: %s", result.Status, result.Message)
	}
}

func TestVMAPIQuery_POSTForwardsBody(t *testing.T) {
	const formBody = "match%5B%5D=up%7Bjob%3D%22a%22%7D&limit=10"
	newResourceRequest := func(srv *httptest.Server) *http.Request {
		pluginCtx := backend.PluginContext{
			DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
				URL:      srv.URL,
				JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":""}`),
			},
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/series?from_url=1", strings.NewReader(formBody))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return req.WithContext(backend.WithPluginContext(context.Background(), pluginCtx))
	}
	assertUpstream := func(t *testing.T, r *http.Request) {
		t.Helper()
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.RawQuery != "from_url=1" {
			t.Errorf("expected the query string to be forwarded, got %q", r.URL.RawQuery)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected Content-Type: %q", ct)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %s", err)
		}
		if string(body) != formBody {
			t.Errorf("unexpected body: %q", body)
		}
	}

	t.Run("forwards method, body and Content-Type", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assertUpstream(t, r)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"success","data":[]}`))
		}))
		defer srv.Close()

		rr := httptest.NewRecorder()
		NewDatasource().VMAPIQuery(rr, newResourceRequest(srv))
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
		}
	})

	t.Run("retry after a dropped connection resends the body", func(t *testing.T) {
		attempts := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if attempts == 1 {
				conn, _, _ := w.(http.Hijacker).Hijack()
				_ = conn.Close()
				return
			}
			assertUpstream(t, r)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"success","data":[]}`))
		}))
		defer srv.Close()

		rr := httptest.NewRecorder()
		NewDatasource().VMAPIQuery(rr, newResourceRequest(srv))
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
		}
		if attempts != 2 {
			t.Errorf("expected 2 attempts, got %d", attempts)
		}
	})
}

// Grafana builds resource requests without a body for GET, so req.Body is nil (not http.NoBody).
func TestVMAPIQuery_GETWithoutBody(t *testing.T) {
	var gotMethod, gotQuery string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotQuery = r.URL.RawQuery
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":[]}`))
	}))
	defer srv.Close()

	pluginCtx := backend.PluginContext{
		DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
			URL:      srv.URL,
			JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":""}`),
		},
	}
	ctx := backend.WithPluginContext(context.Background(), pluginCtx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/labels?limit=5", nil)
	if err != nil {
		t.Fatalf("failed to create request: %s", err)
	}
	if req.Body != nil {
		t.Fatal("expected a nil request body")
	}

	rr := httptest.NewRecorder()
	NewDatasource().VMAPIQuery(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if gotMethod != http.MethodGet {
		t.Errorf("expected GET, got %s", gotMethod)
	}
	if gotQuery != "limit=5" {
		t.Errorf("expected the query string to be forwarded, got %q", gotQuery)
	}
	if len(gotBody) != 0 {
		t.Errorf("expected an empty body, got %q", gotBody)
	}
}

func TestVMUIQuery(t *testing.T) {
	newRequest := func(t *testing.T, body io.Reader) *http.Request {
		t.Helper()
		pluginCtx := backend.PluginContext{
			DataSourceInstanceSettings: &backend.DataSourceInstanceSettings{
				URL:      "http://vm:8428",
				JSONData: []byte(`{"httpMethod":"POST","customQueryParameters":"nocache=1"}`),
			},
		}
		ctx := backend.WithPluginContext(context.Background(), pluginCtx)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/vmui", body)
		if err != nil {
			t.Fatalf("failed to create request: %s", err)
		}
		return req
	}

	t.Run("nil body returns a client error", func(t *testing.T) {
		// The SDK resource adapter passes a nil body when the request has no body.
		req := newRequest(t, nil)
		if req.Body != nil {
			t.Fatal("expected a nil request body")
		}

		rr := httptest.NewRecorder()
		NewDatasource().VMUIQuery(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
		}
	})

	t.Run("invalid json returns a client error", func(t *testing.T) {
		req := newRequest(t, strings.NewReader(`{"vmui": `))

		rr := httptest.NewRecorder()
		NewDatasource().VMUIQuery(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
		}
	})

	t.Run("trailing data after json returns a client error", func(t *testing.T) {
		req := newRequest(t, strings.NewReader(`{"vmui": {}} garbage`))

		rr := httptest.NewRecorder()
		NewDatasource().VMUIQuery(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
		}
	})

	t.Run("valid request returns the vmui url", func(t *testing.T) {
		req := newRequest(t, strings.NewReader(`{"vmui": {"expr": "up"}}`))

		rr := httptest.NewRecorder()
		NewDatasource().VMUIQuery(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rr.Code, rr.Body.String())
		}
		var resp struct {
			VMUIURL string `json:"vmuiURL"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response %q: %s", rr.Body.String(), err)
		}
		want := "http://vm:8428/vmui?#/?g0.expr=up&nocache=1"
		if resp.VMUIURL != want {
			t.Errorf("expected vmui url %q, got %q", want, resp.VMUIURL)
		}
	})
}

func TestQuery_ErrorsDoNotContainRequestURL(t *testing.T) {
	const secret = "token=secret"
	newInstance := func(t *testing.T, srvURL string) *DatasourceInstance {
		t.Helper()
		settings := backend.DataSourceInstanceSettings{
			URL:      srvURL,
			JSONData: []byte(`{"httpMethod":"GET","customQueryParameters":"` + secret + `"}`),
		}
		inst, err := newDatasourceInstance(context.Background(), settings)
		if err != nil {
			t.Fatalf("failed to create instance: %s", err)
		}
		return inst.(*DatasourceInstance)
	}
	query := backend.DataQuery{
		RefID: "A",
		JSON:  []byte(`{"refId":"A","instant":true,"expr":"up"}`),
	}

	t.Run("non-200 response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))
		defer srv.Close()

		resp := newInstance(t, srv.URL).query(context.Background(), query, false)
		if resp.Error == nil {
			t.Fatal("expected an error")
		}
		if strings.Contains(resp.Error.Error(), srv.URL) || strings.Contains(resp.Error.Error(), secret) {
			t.Fatalf("expected the error to hide the request url, got %q", resp.Error)
		}
		if !strings.Contains(resp.Error.Error(), "502") {
			t.Fatalf("expected the status code in the error, got %q", resp.Error)
		}
	})

	t.Run("connection error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
		srv.Close()

		resp := newInstance(t, srv.URL).query(context.Background(), query, false)
		if resp.Error == nil {
			t.Fatal("expected an error")
		}
		// The network error keeps host:port on purpose, only the path and the query parameters must be hidden
		if strings.Contains(resp.Error.Error(), instantQueryPath) || strings.Contains(resp.Error.Error(), secret) {
			t.Fatalf("expected the error to hide the request url, got %q", resp.Error)
		}
	})
}
