package bril

type Hook func(*Error)

var hooks []Hook

func RegisterHook(h Hook) {
	if h == nil {
		return
	}

	hooks = append(hooks, h)
}

// Hooks are executed synchronously.
// Hooks must be fast and non-blocking.
func runHooks(e *Error) {
	for _, h := range hooks {
		func() {
			defer func() {
				_ = recover()
			}()
			h(e)
		}()
	}
}
