package api

type dataFunc func() any

// Request Config
type RequestConfig struct {
	getPayloadObject     dataFunc
	getQueryParamsObject dataFunc
}

func NewRequestConfig(getPayloadObject dataFunc, getQueryParamsObject dataFunc) RequestConfig {
	return RequestConfig{
		getPayloadObject:     getPayloadObject,
		getQueryParamsObject: getQueryParamsObject,
	}
}

// API Request

type RequestData struct {
	payload     any
	queryParams any
	pathParams  any
}

func (requestData RequestData) GetPayload() any {
	return requestData.payload
}

func (requestData RequestData) GetQueryParams() any {
	return requestData.queryParams
}

func (requestData RequestData) GetPathParams() any {
	return requestData.pathParams
}

// API Response

type ApiResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (appErr *AppError) Error() string {
	return appErr.Message
}

func NewAppError(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}
