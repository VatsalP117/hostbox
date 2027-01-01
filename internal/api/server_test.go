package api

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/VatsalP117/hostbox/internal/config"
	"github.com/labstack/echo/v4"
)

func TestNewServer_ClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		xff        string
		want       string
	}{
		{"client behind private proxy", "172.18.0.2:1234", "203.0.113.7", "203.0.113.7"},
		{"spoofed entry before proxy value", "172.18.0.2:1234", "198.51.100.1, 203.0.113.7", "203.0.113.7"},
		{"direct public client cannot spoof", "203.0.113.9:1234", "198.51.100.1", "203.0.113.9"},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	e := NewServer(&config.Config{}, nil, nil, logger).Echo
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			req.Header.Set(echo.HeaderXForwardedFor, tt.xff)
			if got := e.NewContext(req, httptest.NewRecorder()).RealIP(); got != tt.want {
				t.Errorf("RealIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
