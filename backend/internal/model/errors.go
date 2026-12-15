package model

import "errors"

var ErrRateLimited = errors.New("rate limited")

type InputError struct {
	Message string
}

func NewInputError(message string) *InputError {
	return &InputError{Message: message}
}

func (e *InputError) Error() string {
	return "invalid input: " + e.Message
}
