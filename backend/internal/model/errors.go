package model

import "errors"

var ErrInvalidInput = errors.New("invalid input")

// Error codes sent to the client in ErrorResponse.Code.
const (
	CodeInvalidJSON         = "invalid_json"
	CodeBodyTooLarge        = "body_too_large"
	CodeLanguageRequired    = "language_required"
	CodeUnsupportedLanguage = "unsupported_language"
	CodeCodeRequired        = "code_required"
	CodeCodeTooLarge        = "code_too_large"
	CodeTimeout             = "timeout"
	CodeLinterFailed        = "linter_failed"
)

type InputError struct {
	Code    string
	Message string
}

func NewInputError(code, message string) *InputError {
	return &InputError{Code: code, Message: message}
}

func (e *InputError) Error() string {
	return ErrInvalidInput.Error() + ": " + e.Message
}

func (e *InputError) Is(target error) bool {
	return target == ErrInvalidInput
}
