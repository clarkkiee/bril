package bril

import (
	"crypto/sha1"
	"encoding/hex"
)

func (e *Error) Fingerprint() string {
	if e == nil {
		return ""
	}

	if e.fingerprint != "" {
		return e.fingerprint
	}

	h := sha1.New()
	h.Write([]byte(e.code))
	h.Write([]byte("|"))
	h.Write([]byte(e.file))
	h.Write([]byte("|"))

	if len(e.trace) > 0 {
		h.Write([]byte(e.trace[0].Function))
	}

	e.fingerprint = hex.EncodeToString(h.Sum(nil))
	return e.fingerprint
}
