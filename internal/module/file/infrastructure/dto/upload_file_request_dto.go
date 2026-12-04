package dto

import "mime/multipart"

type UploadFileRequestDTO struct {
	OperationUUID string                `form-data:"operation_uuid" validate:"required"`
	File          *multipart.FileHeader `form-data:"file" validate:"required"`
}
