package main

import (
	"context"
	"gin-app/internal/db"
	"gin-app/internal/logger"
	"gin-app/internal/server"
	"os"
)

func main() {
	log := logger.New()
	log.Info("Start the ginapp logs")

	// open pool connectiont to DB
	ctx := context.Background()
	if err := db.Init(ctx); err != nil {
		log.Error("failed to init db", "error", err)
		os.Exit(1)
	}
	defer db.Pool.Close()

	r := server.NewRouter(log)
	r.Run(":8081")
}
