package request

type UploadFileRequestDTO struct {
	OperationUUID string `form-data:"operation_uuid" validate:"required"`
	File          byte   `form-data:"file" validate:"required"`
}
