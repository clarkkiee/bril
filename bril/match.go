package bril

import "errors"

func Is(err error, code Code) bool {
	var be *Error
	if errors.As(err, &be) {
		return be.code == code
	}

	return false
}
