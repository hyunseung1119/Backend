package model

import "fmt"

// AppError is a structured application error (RFC 9457 inspired).
type AppError struct {
	Code    int    `json:"code"`
	Type    string `json:"type"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Type, e.Message)
}

// Common error constructors — never expose internal details to clients.

func ErrNotFound(resource string) *AppError {
	return &AppError{
		Code:    404,
		Type:    "not_found",
		Message: fmt.Sprintf("%s not found", resource),
	}
}

func ErrBadRequest(message string) *AppError {
	return &AppError{
		Code:    400,
		Type:    "bad_request",
		Message: message,
	}
}

func ErrConflict(message string) *AppError {
	return &AppError{
		Code:    409,
		Type:    "conflict",
		Message: message,
	}
}

func ErrInternal() *AppError {
	return &AppError{
		Code:    500,
		Type:    "internal_error",
		Message: "an internal error occurred",
	}
}
