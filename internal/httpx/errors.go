package httpx

// ErrorCode is a stable, machine-readable error code returned to API clients.
type ErrorCode string

const (
	CodeInvalidRequest ErrorCode = "INVALID_REQUEST"
	CodeNotFound       ErrorCode = "NOT_FOUND"
	CodeInternalError  ErrorCode = "INTERNAL_ERROR"
	CodeDBUnavailable  ErrorCode = "DB_UNAVAILABLE"
)

// ErrorResponse defines the standard JSON error shape for all endpoints.
type ErrorResponse struct {
	Code  ErrorCode `json:"code"`
	Error string    `json:"error"`
}
