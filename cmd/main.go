package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "SERVER\t", log.Ldate|log.Ltime)
	logger.Println("Сервер запускается...")

	srv := server.HttpRouter(logger)

	err := srv.Http.ListenAndServe()
	if err != nil {
		logger.Fatalf("Ошибка запуска сервера: %v\n", err)
	}
}
