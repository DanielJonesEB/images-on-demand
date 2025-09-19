package middleware

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
)

// OCIError represents an OCI-compliant error response
type OCIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Detail  interface{} `json:"detail,omitempty"`
}

// OCIErrorResponse represents the full OCI error response structure
type OCIErrorResponse struct {
	Errors []OCIError `json:"errors"`
}

// ErrorType represents different types of application errors
type ErrorType string

const (
	ErrorTypeValidation ErrorType = "VALIDATION_ERROR"
	ErrorTypeNotFound   ErrorType = "NOT_FOUND"
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED"
	ErrorTypeForbidden  ErrorType = "FORBIDDEN"
	ErrorTypeConflict   ErrorType = "CONFLICT"
	ErrorTypeInternal   ErrorType = "INTERNAL_ERROR"
	ErrorTypeBuildInProgress ErrorType = "BUILD_IN_PROGRESS"
	ErrorTypeManifestUnknown ErrorType = "MANIFEST_UNKNOWN"
	ErrorTypeBlobUnknown ErrorType = "BLOB_UNKNOWN"
	ErrorTypeNameInvalid ErrorType = "NAME_INVALID"
	ErrorTypeTagInvalid ErrorType = "TAG_INVALID"
	ErrorTypeDigestInvalid ErrorType = "DIGEST_INVALID"
	ErrorTypeUnsupported ErrorType = "UNSUPPORTED"
)

// AppError represents an application-level error with context
type AppError struct {
	Type    ErrorType
	Message string
	Detail  interface{}
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// ErrorRecovery provides panic recovery and error standardization
func ErrorRecovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("Panic recovered",
						slog.String("error", fmt.Sprintf("%v", err)),
						slog.String("stack", string(debug.Stack())),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
					)

					WriteOCIError(w, &AppError{
						Type:    ErrorTypeInternal,
						Message: "Internal server error",
					}, http.StatusInternalServerError)
				}
			}()

			// Create a custom ResponseWriter to capture status codes
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(wrapped, r)

			// Log errors for non-2xx status codes
			if wrapped.statusCode >= 400 {
				logger.Warn("HTTP error response",
					slog.Int("status", wrapped.statusCode),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.String("user_agent", r.UserAgent()),
				)
			}
		})
	}
}

// WriteOCIError writes an OCI-compliant error response
func WriteOCIError(w http.ResponseWriter, appErr *AppError, statusCode int) {
	// Map application error types to OCI error codes
	var ociCode string
	switch appErr.Type {
	case ErrorTypeManifestUnknown:
		ociCode = "MANIFEST_UNKNOWN"
	case ErrorTypeBlobUnknown:
		ociCode = "BLOB_UNKNOWN"
	case ErrorTypeNameInvalid:
		ociCode = "NAME_INVALID"
	case ErrorTypeTagInvalid:
		ociCode = "TAG_INVALID"
	case ErrorTypeDigestInvalid:
		ociCode = "DIGEST_INVALID"
	case ErrorTypeUnsupported:
		ociCode = "UNSUPPORTED"
	case ErrorTypeBuildInProgress:
		ociCode = "BUILD_IN_PROGRESS"
	case ErrorTypeUnauthorized:
		ociCode = "UNAUTHORIZED"
	case ErrorTypeForbidden:
		ociCode = "DENIED"
	default:
		ociCode = string(appErr.Type)
	}

	errorResponse := OCIErrorResponse{
		Errors: []OCIError{
			{
				Code:    ociCode,
				Message: appErr.Message,
				Detail:  appErr.Detail,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		// Fallback to plain text if JSON encoding fails
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// WriteStandardError writes a standard HTTP error (for non-OCI endpoints)
func WriteStandardError(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
}

// ParseError attempts to extract structured error information from various error types
func ParseError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}

	// Parse common error patterns
	errStr := strings.ToLower(err.Error())

	switch {
	case strings.Contains(errStr, "not found"):
		return &AppError{
			Type:    ErrorTypeNotFound,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "unauthorized"):
		return &AppError{
			Type:    ErrorTypeUnauthorized,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "forbidden"):
		return &AppError{
			Type:    ErrorTypeForbidden,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "conflict"):
		return &AppError{
			Type:    ErrorTypeConflict,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "build") && strings.Contains(errStr, "progress"):
		return &AppError{
			Type:    ErrorTypeBuildInProgress,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "manifest") && strings.Contains(errStr, "unknown"):
		return &AppError{
			Type:    ErrorTypeManifestUnknown,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "blob") && strings.Contains(errStr, "unknown"):
		return &AppError{
			Type:    ErrorTypeBlobUnknown,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "invalid") && (strings.Contains(errStr, "name") || strings.Contains(errStr, "repository")):
		return &AppError{
			Type:    ErrorTypeNameInvalid,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "invalid") && strings.Contains(errStr, "tag"):
		return &AppError{
			Type:    ErrorTypeTagInvalid,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "invalid") && strings.Contains(errStr, "digest"):
		return &AppError{
			Type:    ErrorTypeDigestInvalid,
			Message: err.Error(),
			Cause:   err,
		}
	case strings.Contains(errStr, "validation"):
		return &AppError{
			Type:    ErrorTypeValidation,
			Message: err.Error(),
			Cause:   err,
		}
	default:
		return &AppError{
			Type:    ErrorTypeInternal,
			Message: err.Error(),
			Cause:   err,
		}
	}
}

// NewAppError creates a new application error
func NewAppError(errorType ErrorType, message string, detail interface{}) *AppError {
	return &AppError{
		Type:    errorType,
		Message: message,
		Detail:  detail,
	}
}

// NewAppErrorWithCause creates a new application error with a cause
func NewAppErrorWithCause(errorType ErrorType, message string, cause error) *AppError {
	return &AppError{
		Type:    errorType,
		Message: message,
		Cause:   cause,
	}
}

// responseWriter wraps http.ResponseWriter to capture status codes
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}