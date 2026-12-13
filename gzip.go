package main

import (
	"compress/gzip"
	"net/http"
	"strings"
)

type gzipResponseWriter struct {
	http.ResponseWriter
	status   int
	wrote    bool
	compress bool
	gz       *gzip.Writer
}

func (w *gzipResponseWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.status = status
	w.wrote = true
	if w.compress && status == http.StatusOK {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Del("Content-Length")
		w.gz = gzip.NewWriter(w.ResponseWriter)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *gzipResponseWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	if w.gz != nil {
		return w.gz.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

func (w *gzipResponseWriter) close() {
	if w.gz != nil {
		_ = w.gz.Close()
	}
}

// serveGzip сжимает текстовую статику, если клиент умеет gzip.
func serveGzip(w http.ResponseWriter, r *http.Request, next http.Handler) {
	compressible := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") &&
		r.Method == http.MethodGet &&
		(strings.HasSuffix(r.URL.Path, ".css") || strings.HasSuffix(r.URL.Path, ".js") ||
			strings.HasSuffix(r.URL.Path, ".html") || strings.HasSuffix(r.URL.Path, ".svg") || r.URL.Path == "/")
	if !compressible {
		next.ServeHTTP(w, r)
		return
	}
	gw := &gzipResponseWriter{ResponseWriter: w, compress: true}
	defer gw.close()
	next.ServeHTTP(gw, r)
}
