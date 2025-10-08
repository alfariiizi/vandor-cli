// Package errors provides structured error types and utilities for the Vandor CLI
package errors

import (
	"fmt"
	"strings"
)

// ErrorCode represents a unique error type identifier
type ErrorCode string

const (
	// Validation errors
	ErrCodeValidation     ErrorCode = "VALIDATION_ERROR"
	ErrCodeInvalidInput   ErrorCode = "INVALID_INPUT"
	ErrCodeInvalidFormat  ErrorCode = "INVALID_FORMAT"
	ErrCodeMissingField   ErrorCode = "MISSING_FIELD"
	ErrCodeInvalidName    ErrorCode = "INVALID_NAME"
	ErrCodeEmptyValue     ErrorCode = "EMPTY_VALUE"

	// File system errors
	ErrCodeFileNotFound   ErrorCode = "FILE_NOT_FOUND"
	ErrCodeDirNotFound    ErrorCode = "DIR_NOT_FOUND"
	ErrCodeFileExists     ErrorCode = "FILE_EXISTS"
	ErrCodeDirExists      ErrorCode = "DIR_EXISTS"
	ErrCodeReadFailed     ErrorCode = "READ_FAILED"
	ErrCodeWriteFailed    ErrorCode = "WRITE_FAILED"
	ErrCodePermission     ErrorCode = "PERMISSION_DENIED"

	// Project errors
	ErrCodeNotInitialized ErrorCode = "NOT_INITIALIZED"
	ErrCodeAlreadyExists  ErrorCode = "ALREADY_EXISTS"
	ErrCodeNotFound       ErrorCode = "NOT_FOUND"
	ErrCodeConflict       ErrorCode = "CONFLICT"
	ErrCodeInvalidProject ErrorCode = "INVALID_PROJECT"

	// Network errors
	ErrCodeNetworkFailed  ErrorCode = "NETWORK_FAILED"
	ErrCodeDownloadFailed ErrorCode = "DOWNLOAD_FAILED"
	ErrCodeTimeout        ErrorCode = "TIMEOUT"

	// Template errors
	ErrCodeTemplateError  ErrorCode = "TEMPLATE_ERROR"
	ErrCodeParseError     ErrorCode = "PARSE_ERROR"
	ErrCodeRenderError    ErrorCode = "RENDER_ERROR"

	// Generation errors
	ErrCodeGenerationFailed ErrorCode = "GENERATION_FAILED"
	ErrCodeSyncFailed       ErrorCode = "SYNC_FAILED"

	// VPKG errors
	ErrCodePackageNotFound  ErrorCode = "PACKAGE_NOT_FOUND"
	ErrCodePackageExists    ErrorCode = "PACKAGE_EXISTS"
	ErrCodeInstallFailed    ErrorCode = "INSTALL_FAILED"
	ErrCodeRemoveFailed     ErrorCode = "REMOVE_FAILED"
	ErrCodeRegistryFailed   ErrorCode = "REGISTRY_FAILED"

	// Internal errors
	ErrCodeInternal       ErrorCode = "INTERNAL_ERROR"
	ErrCodeUnknown        ErrorCode = "UNKNOWN_ERROR"
)

// VandorError represents a structured error with context and suggestions
type VandorError struct {
	Code        ErrorCode
	Message     string
	Details     string
	Suggestions []string
	Cause       error
}

// Error implements the error interface
func (e *VandorError) Error() string {
	var sb strings.Builder

	// Main message
	sb.WriteString(e.Message)

	// Details if present
	if e.Details != "" {
		sb.WriteString("\n\n")
		sb.WriteString(e.Details)
	}

	// Suggestions if present
	if len(e.Suggestions) > 0 {
		sb.WriteString("\n\nSuggestions:")
		for _, suggestion := range e.Suggestions {
			sb.WriteString("\n  • ")
			sb.WriteString(suggestion)
		}
	}

	// Underlying cause if present
	if e.Cause != nil {
		sb.WriteString("\n\nCause: ")
		sb.WriteString(e.Cause.Error())
	}

	return sb.String()
}

// Unwrap returns the underlying error
func (e *VandorError) Unwrap() error {
	return e.Cause
}

// New creates a new VandorError
func New(code ErrorCode, message string) *VandorError {
	return &VandorError{
		Code:    code,
		Message: message,
	}
}

// Wrap wraps an existing error with VandorError context
func Wrap(err error, code ErrorCode, message string) *VandorError {
	return &VandorError{
		Code:    code,
		Message: message,
		Cause:   err,
	}
}

// WithDetails adds details to an error
func (e *VandorError) WithDetails(details string) *VandorError {
	e.Details = details
	return e
}

// WithSuggestion adds a suggestion to an error
func (e *VandorError) WithSuggestion(suggestion string) *VandorError {
	e.Suggestions = append(e.Suggestions, suggestion)
	return e
}

// WithSuggestions adds multiple suggestions to an error
func (e *VandorError) WithSuggestions(suggestions ...string) *VandorError {
	e.Suggestions = append(e.Suggestions, suggestions...)
	return e
}

// Common error constructors

// NewValidationError creates a validation error
func NewValidationError(field, reason string) *VandorError {
	return New(ErrCodeValidation, fmt.Sprintf("Validation failed for '%s': %s", field, reason))
}

// NewInvalidNameError creates an invalid name error
func NewInvalidNameError(name, expected string) *VandorError {
	return New(ErrCodeInvalidName, fmt.Sprintf("Invalid name '%s'", name)).
		WithDetails(fmt.Sprintf("Expected format: %s", expected)).
		WithSuggestion("Use PascalCase for domain and component names (e.g., UserProfile, CreateOrder)").
		WithSuggestion("Use lowercase with underscores for database tables (e.g., user_profiles, orders)")
}

// NewFileNotFoundError creates a file not found error
func NewFileNotFoundError(path string) *VandorError {
	return New(ErrCodeFileNotFound, fmt.Sprintf("File not found: %s", path)).
		WithSuggestion("Check if the file path is correct").
		WithSuggestion("Ensure you're in the correct directory")
}

// NewDirNotFoundError creates a directory not found error
func NewDirNotFoundError(path string) *VandorError {
	return New(ErrCodeDirNotFound, fmt.Sprintf("Directory not found: %s", path)).
		WithSuggestion("Check if the directory path is correct").
		WithSuggestion("Run 'vandor init' if this is a new project")
}

// NewFileExistsError creates a file exists error
func NewFileExistsError(path string) *VandorError {
	return New(ErrCodeFileExists, fmt.Sprintf("File already exists: %s", path)).
		WithSuggestion("Remove the existing file or use a different name").
		WithSuggestion("Use --force flag to overwrite (if supported)")
}

// NewNotInitializedError creates a not initialized error
func NewNotInitializedError() *VandorError {
	return New(ErrCodeNotInitialized, "Not a Vandor project").
		WithDetails("Could not find vandor-config.yaml or go.mod").
		WithSuggestion("Run 'vandor init <project-name>' to initialize a new project").
		WithSuggestion("Navigate to your Vandor project directory")
}

// NewAlreadyExistsError creates an already exists error
func NewAlreadyExistsError(resourceType, name string) *VandorError {
	return New(ErrCodeAlreadyExists, fmt.Sprintf("%s '%s' already exists", resourceType, name)).
		WithSuggestion(fmt.Sprintf("Use a different %s name", strings.ToLower(resourceType))).
		WithSuggestion("Check existing components with 'vandor list'")
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resourceType, name string) *VandorError {
	return New(ErrCodeNotFound, fmt.Sprintf("%s '%s' not found", resourceType, name)).
		WithSuggestion(fmt.Sprintf("Check available %ss with 'vandor list'", strings.ToLower(resourceType))).
		WithSuggestion("Verify the name is spelled correctly")
}

// NewConflictError creates a conflict error
func NewConflictError(description string) *VandorError {
	return New(ErrCodeConflict, fmt.Sprintf("Conflict detected: %s", description))
}

// NewNetworkError creates a network error
func NewNetworkError(operation string, err error) *VandorError {
	return Wrap(err, ErrCodeNetworkFailed, fmt.Sprintf("Network operation failed: %s", operation)).
		WithSuggestion("Check your internet connection").
		WithSuggestion("Verify any proxy settings").
		WithSuggestion("Try again later if the service is temporarily unavailable")
}

// NewDownloadError creates a download error
func NewDownloadError(resource string, err error) *VandorError {
	return Wrap(err, ErrCodeDownloadFailed, fmt.Sprintf("Failed to download: %s", resource)).
		WithSuggestion("Check your internet connection").
		WithSuggestion("Verify the resource URL is correct").
		WithSuggestion("Use --local flag to use local templates (if available)")
}

// NewTemplateError creates a template error
func NewTemplateError(operation string, err error) *VandorError {
	return Wrap(err, ErrCodeTemplateError, fmt.Sprintf("Template error during %s", operation)).
		WithSuggestion("Check template syntax and variables").
		WithSuggestion("Report this issue if it's a built-in template")
}

// NewGenerationError creates a code generation error
func NewGenerationError(component string, err error) *VandorError {
	return Wrap(err, ErrCodeGenerationFailed, fmt.Sprintf("Failed to generate %s", component)).
		WithSuggestion("Check that all required fields are provided").
		WithSuggestion("Verify project structure is intact").
		WithSuggestion("Run 'vandor sync all' to regenerate all components")
}

// NewPackageNotFoundError creates a package not found error
func NewPackageNotFoundError(packageName string) *VandorError {
	return New(ErrCodePackageNotFound, fmt.Sprintf("Package '%s' not found", packageName)).
		WithSuggestion("Run 'vandor vpkg list' to see available packages").
		WithSuggestion("Run 'vandor vpkg search <keyword>' to search packages").
		WithSuggestion("Check package name spelling")
}

// NewPackageExistsError creates a package exists error
func NewPackageExistsError(packageName string) *VandorError {
	return New(ErrCodePackageExists, fmt.Sprintf("Package '%s' is already installed", packageName)).
		WithSuggestion("Remove the package first with 'vandor vpkg remove'").
		WithSuggestion("Use --force flag to reinstall (if supported)")
}

// NewInstallError creates a package installation error
func NewInstallError(packageName string, err error) *VandorError {
	return Wrap(err, ErrCodeInstallFailed, fmt.Sprintf("Failed to install package '%s'", packageName)).
		WithSuggestion("Check package compatibility with your project").
		WithSuggestion("Verify dependencies are met").
		WithSuggestion("Check installation logs for details")
}

// NewInternalError creates an internal error
func NewInternalError(description string, err error) *VandorError {
	return Wrap(err, ErrCodeInternal, fmt.Sprintf("Internal error: %s", description)).
		WithSuggestion("This is likely a bug - please report it").
		WithSuggestion("Include the full error message and steps to reproduce")
}

// IsCode checks if an error has a specific error code
func IsCode(err error, code ErrorCode) bool {
	var vandorErr *VandorError
	if As(err, &vandorErr) {
		return vandorErr.Code == code
	}
	return false
}

// As is a helper for errors.As
func As(err error, target interface{}) bool {
	if err == nil {
		return false
	}

	// Direct type assertion
	if vandorErr, ok := err.(*VandorError); ok {
		if targetPtr, ok := target.(**VandorError); ok {
			*targetPtr = vandorErr
			return true
		}
	}

	// Check if error implements Unwrap
	if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
		return As(unwrapper.Unwrap(), target)
	}

	return false
}
