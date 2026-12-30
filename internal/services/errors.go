package services

import (
	"errors"
	"net/http"

	"gorm.io/gorm"
)

// Error is a failure whose message is safe to show to the client.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(status int, message string) error { return &Error{status, message} }

func invalid(message string) error { return fail(http.StatusBadRequest, message) }

func notFound(err error, what string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fail(http.StatusNotFound, what+" tidak ditemukan")
	}
	return err
}
