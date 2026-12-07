package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
)

func serve(server *http.Server, certFile, keyFile string) error {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	// Буфер позволяет горутине завершиться после остановки сервера
	stopped := make(chan error, 1)
	go func() {
		stopped <- server.ListenAndServeTLS(certFile, keyFile)
	}()

	select {
	case err := <-stopped:
		return err
	case <-interrupt:
		// После Ctrl+C ждём текущие запросы перед закрытием журнала
		return server.Shutdown(context.Background())
	}
}
