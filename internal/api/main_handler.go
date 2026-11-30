package api

import (
	_ "file-service/docs"
	"file-service/internal/app"
	"fmt"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func HandleRequest(a *app.App) error {
	return http.ListenAndServe(fmt.Sprintf(":%d", app.Env.AppPort), NewRouter(a))
}

func NewRouter(a *app.App) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health-check", HealthCheck)
	mux.Handle("GET /swagger/", httpSwagger.Handler(httpSwagger.URL("doc.json")))
	a.Logger.Printf("Application is listening %s", app.Env.AppUrl)
	return mux
}
