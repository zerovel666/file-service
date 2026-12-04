package api_v1

import (
	"context"
	"file-service/internal/http/req"
	"file-service/internal/http/resp"
	"file-service/internal/module/file/infrastructure/dto"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"uuid"
)

type FileService interface {
	GenOperation(context.Context, dto.GetOperationUUIDRequestDTO) (dto.GenOperationResult, resp.APIError)
	UploadByOperation(context.Context, dto.UploadFileRequestDTO) (dto.UploadResult, resp.APIError)
	ReadFile(context.Context, string) (dto.ReadFileResult, resp.APIError)
}

type FileHandler struct {
	s FileService
}

func NewFileHandler(s FileService) *FileHandler {
	return &FileHandler{s: s}
}

func (h *FileHandler) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/upload", http.HandlerFunc(h.UploadByOperationUUID))
	mux.Handle("GET /api/v1/operation-upload", http.HandlerFunc((h.GetUploadOperationUUID)))
	mux.Handle("GET /api/v1/file/{file_uuid}", http.HandlerFunc((h.ReadFileByUUID)))
}

func (h *FileHandler) GetUploadOperationUUID(w http.ResponseWriter, r *http.Request) {
	dto, err := req.Parse[dto.GetOperationUUIDRequestDTO](r)
	if err != nil {
		resp.BadRequest(w, err.Error())
		return
	}

	result, appErr := h.s.GenOperation(r.Context(), dto)
	if appErr != nil {
		resp.WriteJSON(w, appErr.GetHTTPStatus(), appErr.GetResponse())
		return
	}

	resp.WriteJSON(w, 200, resp.SuccessAPIResponse(
		"OPERATION_GENERATED",
		[]resp.Message{
			{Lang: "RU", Message: "Операция загрузки файла создана"},
			{Lang: "KZ", Message: "Файлды жүктеу операциясы жасалды"},
			{Lang: "EN", Message: "Upload file operation is creating"},
		},
		result,
	))
}

func (h *FileHandler) UploadByOperationUUID(w http.ResponseWriter, r *http.Request) {
	dto, err := req.Parse[dto.UploadFileRequestDTO](r)
	if err != nil {
		resp.BadRequest(w, err.Error())
		return
	}

	result, appErr := h.s.UploadByOperation(r.Context(), dto)
	if appErr != nil {
		resp.WriteJSON(w, appErr.GetHTTPStatus(), appErr.GetResponse())
		return
	}

	resp.WriteJSON(w, 200, resp.SuccessAPIResponse(
		"FILE_UPLOADED",
		[]resp.Message{
			{Lang: "RU", Message: "Файл успешно загружен"},
			{Lang: "KZ", Message: "Файл сәтті жүктелді"},
			{Lang: "EN", Message: "The file was uploaded successfully"},
		},
		result,
	))
}

func (h *FileHandler) ReadFileByUUID(w http.ResponseWriter, r *http.Request) {
	file_uuid := r.PathValue("file_uuid")
	if _, err := uuid.Parse(file_uuid); err != nil {
		resp.BadRequest(w, "Требуется UUID файла")
		return
	}

	result, err := h.s.ReadFile(r.Context(), file_uuid)
	if err != nil {
		resp.WriteJSON(w, err.GetHTTPStatus(), err.GetResponse())
		return
	}
	defer result.Body.Close()
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, result.Filename, result.Extension))
	w.Header().Set("Content-Type", result.ContentType)
	if result.Size >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(result.Size, 10))
	}

	if _, err := io.Copy(w, result.Body); err != nil {
		slog.Error("Не удалось передать файл", "error", err)
	}
}
