package request

type GetOperationUUIDRequestDTO struct {
	FileName      string `query:"file_name" validate:"required"`
	FileExtension string `query:"file_extension" validate:"required"`
	FileSize      string `query:"file_size" validate:"required"`
}
