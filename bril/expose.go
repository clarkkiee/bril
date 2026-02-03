package bril

func (e *Error) Expose() map[string]any {
	if e == nil {
		return nil
	}

	out := map[string]any{
		"message":  e.message,
		"code":     e.code,
		"severity": e.severity,
	}

	if isDebug() {
		out["file"] = e.file
		out["line"] = e.line
		out["trace"] = e.trace
		out["context"] = e.context
	}

	return out
}
