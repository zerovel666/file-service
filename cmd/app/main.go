package main

import (
	"context"
	"errors"
	"file-service/internal/api"
	"file-service/internal/app"
	"file-service/internal/app/db"
	"log"
	"time"
)

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d .,../../internal/api,../../internal/http/response -o ../../docs

// @title File Service API
// @version 1.0
// @description API файлового сервиса.
// @BasePath /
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

	if err := api.HandleRequest(&application); err != nil {
		return err
	}

	return nil
}
