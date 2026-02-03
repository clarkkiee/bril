package bril

import "errors"

type Option func(*Error)

func Wrap(err error, code Code, severity Severity, opts ...Option) *Error {
	if err == nil {
		return nil
	}

	var be *Error
	if errors.As(err, &be) {
		return be
	}

	trace := captureStack(defaultStackSkip)
	top := Frame{}
	if len(trace) > 0 {
		top = trace[0]
	}

	e := &Error{
		message:  err.Error(),
		code:     code,
		severity: severity,
		err:      err,
		file:     top.File,
		line:     top.Line,
		trace:    trace,
		context:  make(map[string]any),
	}

	for _, opt := range opts {
		opt(e)
	}

	runHooks(e)
	return e
}
