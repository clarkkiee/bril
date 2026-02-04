package bril

import (
	"runtime"
)

const (
	defaultStackSkip  = 3
	defaultStackDepth = 32
)

func captureStack(skip int) []Frame {
	pcs := make([]uintptr, defaultStackDepth)
	n := runtime.Callers(skip, pcs)

	frames := runtime.CallersFrames(pcs[:n])
	var out []Frame

	for {
		frame, more := frames.Next()
		out = append(out, Frame{
			Function: trimFunction(frame.Function),
			File:     frame.File,
			Line:     frame.Line,
		})

		if !more {
			break
		}
	}

	return out
}

func trimFunction(fn string) string {
	if fn == "" {
		return ""
	}
	for i := len(fn) - 1; i >= 0; i-- {
		if fn[i] == '/' {
			return fn[i+1:]
		}
	}

	return fn
}
