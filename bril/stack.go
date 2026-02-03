package bril

import (
	"runtime"
	"strings"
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
		funcName := frame.Function
		if idx := strings.LastIndex(funcName, "/"); idx != -1 {
			funcName = funcName[idx+1:]
		}
		out = append(out, Frame{
			Function: funcName,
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
