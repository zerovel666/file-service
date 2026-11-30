package api

import (
	"file-service/internal/http/resp"
	"net/http"
)

// HealthCheck godoc
// @Summary Проверка состояния сервиса
// @Tags health
// @Produce json
// @Success 200 {object} resp.Response
// @Router /health-check [get]
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	messages := []resp.Message{
		{Lang: "ru", Message: "Сервер работает"},
		{Lang: "en", Message: "Server is working"},
	}

	resp.WriteJSON(w, http.StatusOK,
		resp.SuccessAPIResponse("SERVER_LIFE", messages, nil),
	)
}
