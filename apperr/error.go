package apperr

import (
	"errors"
)

type AppError struct {
	Code       string
	RC         string
	Message    string // optional override
	Err        error  // original error (optional)
	HttpStatus int
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code string) error {
	return &AppError{Code: code}
}

func Wrap(code string, err error) error {
	return &AppError{Code: code, Err: err}
}

func WithMessage(code string, msg string) error {
	return &AppError{Code: code, Message: msg}
}

func WithMessageWrap(code string, msg string, err error) error {
	return &AppError{Code: code, Message: msg, Err: err}
}

func Get(err error) (*AppError, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}
