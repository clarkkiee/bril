package bril

import "errors"

func From(err error) *Error {
	var be *Error
	if err == nil {
		return nil
	}

	if errors.As(err, &be) {
		return be
	}

	return nil
}
