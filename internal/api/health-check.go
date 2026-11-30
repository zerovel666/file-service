package api

import (
	"file-service/internal/http/response"
	"net/http"
)

// HealthCheck godoc
// @Summary Проверка состояния сервиса
// @Tags health
// @Produce json
// @Success 200 {object} response.Response
// @Router /health-check [get]
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	messages := []response.Message{
		{Lang: "ru", Message: "Сервер работает"},
		{Lang: "en", Message: "Server is working"},
	}

	response.WriteJSON(w, http.StatusOK,
		response.SuccessAPIResponse("SERVER_LIFE", messages, nil),
	)
}
