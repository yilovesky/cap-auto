package main

import (
	"log"

	"cap-auto/internal/config"
	"cap-auto/internal/server"
)

func main() {
	cfg := config.DefaultConfig()
	srv := server.New(cfg)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
