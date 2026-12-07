package main

import (
	"context"
	"net/http"
	"time"
)

func serve(ctx context.Context, server *http.Server, certFile, keyFile string, timeout time.Duration) error {
	stopped := make(chan error, 1)
	go func() {
		stopped <- server.ListenAndServeTLS(certFile, keyFile)
	}()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
	}

	// Даём запросам закончиться до закрытия файла журнала.
	shutdown, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		server.Close()
		return err
	}
	return nil
}
