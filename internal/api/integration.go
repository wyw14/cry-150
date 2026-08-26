package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type APIError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func (e *APIError) Error() string {
	return e.Message
}

func (e *APIError) Unwrap() error {
	return e.Cause
}

func DoorBoundaryError(doorID string, err error) error {
	if err == nil {
		return nil
	}
	status := http.StatusConflict
	code := "door_operation_failed"
	if errors.Is(err, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
		code = "door_timeout"
	}
	return &APIError{Status: status, Code: code, Message: fmt.Sprintf("door %s operation failed: %v", doorID, err), Cause: err}
}

func HTTPStatus(err error) int {
	var apiError *APIError
	if errors.As(err, &apiError) {
		return apiError.Status
	}
	if errors.Is(err, context.Canceled) {
		return 499
	}
	return http.StatusInternalServerError
}
