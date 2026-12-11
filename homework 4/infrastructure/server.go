package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
)

func serve(server *http.Server) error {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	// Буфер позволяет отправить ошибку даже после Ctrl+C
	stopped := make(chan error, 1)
	go func() {
		stopped <- server.ListenAndServe() // Запуск сервера
	}()

	select { // Ждём сигнал от любого из каналов, выполняем первый
	case err := <-stopped:
		return err
	case <-interrupt:
		// По Ctrl+C ждём завершения активных запросов
		return server.Shutdown(context.Background())
	}
}
