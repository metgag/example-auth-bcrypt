package dto

type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func NewSuccessResponse(message string, data any) BaseResponse {
	return BaseResponse{Success: true, Message: message, Data: data}
}

func NewErrorResponse(message string) BaseResponse {
	return BaseResponse{Success: false, Message: message}
}
