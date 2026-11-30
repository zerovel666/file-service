package main

import (
	"context"
	"errors"
	"file-service/internal/app"
	"file-service/internal/app/db"
	"log"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("Application startup error: ", err)
	}
}

func run() error {
	log.Default().Println("File-service is starting")

	cfg, err := app.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.OpenPool(ctx, cfg.DSN())
	if err != nil {
		return errors.New("Open db pool: " + err.Error())
	}
	defer pool.Close()

	application := app.App{
		Ctx:       ctx,
		Logger:    log.Default(),
		TxManager: db.NewTxManager(pool),
	}
	log.Default().Println(application)
	return nil
}
