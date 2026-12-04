package dto

import "io"

type GenOperationResult struct {
	OperationUUID string `json:"operation_uuid"`
}

type UploadResult struct {
	FileUUID string `json:"file_uuid"`
}

type ReadFileResult struct {
	Body        io.ReadCloser
	ContentType string
	Size        int64
	Filename    string
	Extension   string
}
