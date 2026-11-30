package app

import (
	"context"
	"file-service/internal/app/db"
	"log"
)

type App struct {
	Ctx       context.Context
	Logger    *log.Logger
	TxManager *db.TxManager
}
