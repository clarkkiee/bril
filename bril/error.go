package bril

// Code represents a stable classification of an error.
type Code string

const (
	CodeNotFound     Code = "NOT_FOUND"
	CodeInternal     Code = "INTERNAL_ERROR"
	CodeValidation   Code = "VALIDATION_ERROR"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeTimeout      Code = "TIMEOUT"
	CodeConflict     Code = "CONFLICT"
	CodeForbidden    Code = "FORBIDDEN"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityError    Severity = "error"
	SeverityCritical Severity = "critical"
)

type Error struct {
	message     string
	code        Code
	severity    Severity
	status      int
	err         error
	file        string
	line        int
	trace       []Frame
	context     map[string]any
	fingerprint string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	return e.message
}

func (e *Error) Unwrap() error {
	return e.err
}

func (e *Error) Code() Code {
	return e.code
}

func (e *Error) Severity() Severity {
	return e.severity
}

func (e *Error) Status() int {
	return e.status
}

func (e *Error) File() string {
	return e.file
}

func (e *Error) Line() int {
	return e.line
}

func (e *Error) Trace() []Frame {
	if e.trace == nil {
		return nil
	}

	out := make([]Frame, len(e.trace))
	copy(out, e.trace)
	return out
}

func (e *Error) Context() map[string]any {
	out := make(map[string]any, len(e.context))
	for k, v := range e.context {
		out[k] = v
	}
	return out
}

func (e *Error) HasContext() bool {
	return e != nil && len(e.context) > 0
}

func (e *Error) Cause() error {
	if e == nil {
		return nil
	}

	return e.err
}
