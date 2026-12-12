package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

var gzipWriterPool = sync.Pool{
	New: func() any {
		gz, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		return gz
	},
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gw          *gzip.Writer
	wroteHeader bool
	bypass      bool
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	ct := strings.ToLower(g.Header().Get("Content-Type"))
	if code == http.StatusNoContent || code == http.StatusNotModified ||
		strings.Contains(ct, "application/pdf") ||
		strings.Contains(ct, "application/zip") ||
		strings.Contains(ct, "image/") ||
		strings.Contains(ct, "font/") {
		g.bypass = true
		g.ResponseWriter.WriteHeader(code)
		return
	}
	g.Header().Del("Content-Length")
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Add("Vary", "Accept-Encoding")
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.bypass {
		return g.ResponseWriter.Write(b)
	}
	return g.gw.Write(b)
}

// GzipCompression compresses text, JSON, JS, CSS, and HTML responses when the client supports gzip.
func GzipCompression() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				next.ServeHTTP(w, r)
				return
			}
			p := r.URL.Path
			if strings.HasSuffix(p, "/pdf") ||
				strings.HasSuffix(p, "/download") ||
				strings.HasSuffix(p, "/receipt") ||
				strings.HasSuffix(p, "/offer-letter") ||
				strings.HasSuffix(p, ".woff2") ||
				strings.HasSuffix(p, ".woff") ||
				strings.HasSuffix(p, ".png") ||
				strings.HasSuffix(p, ".jpg") {
				next.ServeHTTP(w, r)
				return
			}
			gz := gzipWriterPool.Get().(*gzip.Writer)
			gz.Reset(w)
			grw := &gzipResponseWriter{ResponseWriter: w, gw: gz}
			defer func() {
				if grw.wroteHeader && !grw.bypass {
					_ = gz.Close()
				}
				gz.Reset(io.Discard)
				gzipWriterPool.Put(gz)
			}()
			next.ServeHTTP(grw, r)
		})
	}
}
