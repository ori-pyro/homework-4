package platform

import (
	"net/http"
	"os"
	"time"
)

func Env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func Server(addr string, handler http.Handler, timeout time.Duration) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadTimeout: timeout, ReadHeaderTimeout: timeout, WriteTimeout: timeout}
}

func CertFile() string { return Env("TLS_CERT_FILE", ".local/cert.pem") }
func KeyFile() string  { return Env("TLS_KEY_FILE", ".local/key.pem") }
