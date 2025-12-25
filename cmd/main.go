package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "morse-server: ", log.LstdFlags)

	srv := server.New(logger)

	logger.Fatal(srv.HTTP.ListenAndServe())
}
