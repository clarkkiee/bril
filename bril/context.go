package bril

func WithContext(key string, value any) Option {
	return func(e *Error) {
		if key == "" {
			return
		}

		if e.context == nil {
			e.context = make(map[string]any)
		}

		e.context[key] = value
	}
}
