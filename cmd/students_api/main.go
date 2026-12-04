package main

import (
	"fmt"

	"students-api/internal/config"
)

func main() {
	// load config
	cfg := config.MustLoad()

	// database setup

	// setup router

	// setup server

	fmt.Printf("env: %s, address: %s\n", cfg.Env, cfg.HTTPServer.Addr)
}
