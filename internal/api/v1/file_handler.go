package api_v1

import (
	"context"
	"file-service/internal/api/v1/request"
	"file-service/internal/http/req"
	"file-service/internal/http/resp"
	"net/http"
	"uuid"
)

type FileService interface {
	GenOperation(context.Context, request.GetOperationUUIDRequestDTO) resp.Response
	UploadByOperation(context.Context, request.UploadFileRequestDTO) resp.Response
	ReadFile(context.Context, string) resp.Response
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
	dto, err := req.Parse[request.GetOperationUUIDRequestDTO](r)
	if err != nil {
		resp.BadRequest(w, err.Error())
		return
	}

	resp.WriteJSON(w, 200, h.s.GenOperation(r.Context(), dto))
}

func (h *FileHandler) UploadByOperationUUID(w http.ResponseWriter, r *http.Request) {
	dto, err := req.Parse[request.UploadFileRequestDTO](r)
	if err != nil {
		resp.BadRequest(w, err.Error())
		return
	}

	resp.WriteJSON(w, 200, h.s.UploadByOperation(r.Context(), dto))
}

func (h *FileHandler) ReadFileByUUID(w http.ResponseWriter, r *http.Request) {
	file_uuid := r.PathValue("file_uuid")
	if _, err := uuid.Parse(file_uuid); err != nil {
		resp.BadRequest(w, "Требуется UUID файла")
	}

	resp.WriteJSON(w, 200, h.s.ReadFile(r.Context(), file_uuid))
}
