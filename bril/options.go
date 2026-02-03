package bril

func WithStatus(status int) Option {
	return func(e *Error) {
		e.status = status
	}
}
