package server

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"

	"dingdong-pipeline-range/backend/store"
)

type captureWriter struct {
	header      http.Header
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{header: make(http.Header)}
}

func (c *captureWriter) Header() http.Header {
	return c.header
}

func (c *captureWriter) WriteHeader(code int) {
	if c.wroteHeader {
		return
	}
	c.wroteHeader = true
	c.status = code
}

func (c *captureWriter) Write(p []byte) (int, error) {
	if !c.wroteHeader {
		c.WriteHeader(http.StatusOK)
	}
	if c.body.Len() < 2<<20 {
		remain := (2 << 20) - c.body.Len()
		if len(p) <= remain {
			c.body.Write(p)
		} else {
			c.body.Write(p[:remain])
		}
	}
	return len(p), nil
}

func (c *captureWriter) flushTo(w http.ResponseWriter) {
	dst := w.Header()
	for k, vals := range c.header {
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
	status := c.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	if c.body.Len() > 0 {
		_, _ = w.Write(c.body.Bytes())
	}
}

func flattenHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vals := range h {
		out[strings.ToLower(k)] = strings.Join(vals, ", ")
	}
	return out
}

func buildRecord(r *http.Request, scenario string, reqBody []byte, cw *captureWriter, val store.Validation) store.Record {
	status := cw.status
	if status == 0 {
		status = http.StatusOK
	}
	respBody := cw.body.Bytes()
	return store.Record{
		Scenario:         scenario,
		Method:           r.Method,
		Path:             r.URL.Path,
		Query:            r.URL.RawQuery,
		Host:             r.Host,
		RequestHeaders:   flattenHeaders(r.Header),
		BodyBytes:        len(reqBody),
		BodySHA256:       sha256Hex(reqBody),
		BodyPreviewHex:   store.PreviewHex(reqBody, store.ListPreviewLimit),
		RequestBodyB64:   encodeB64(reqBody, store.DetailPreviewLimit),
		Validation:       val,
		Status:           status,
		ResponseHeaders:  flattenHeaders(cw.Header()),
		ResponseBytes:    len(respBody),
		ResponseBodySHA256: sha256Hex(respBody),
		ResponsePreviewHex: store.PreviewHex(respBody, store.ListPreviewLimit),
		ResponseBodyB64:  encodeB64(respBody, store.DetailPreviewLimit),
	}
}

func encodeB64(data []byte, limit int) string {
	if len(data) > limit {
		data = data[:limit]
	}
	return base64Std(data)
}

func setDiagnosticHeaders(h http.Header, rec store.Record) {
	h.Set("X-Lab-Record-Id", rec.ID)
	h.Set("X-Lab-Scenario", rec.Scenario)
	h.Set("X-Lab-Request-Sha256", rec.BodySHA256)
	h.Set("X-Lab-Request-Bytes", strconv.Itoa(rec.BodyBytes))
}

func isManagementPath(p string) bool {
	if p == "/api/lab/health" || p == "/api/lab/meta" || p == "/api/lab/tools" || p == "/api/lab/sample" || p == "/api/lab/records" || p == "/api/lab/records/reset" {
		return true
	}
	return strings.HasPrefix(p, "/api/lab/records/")
}
