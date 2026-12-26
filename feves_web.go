//go:build js

package main

import (
	"syscall/js"
	"time"
)

// feveLocal : l'heure de chez soi (dans un navigateur, Go ne connaît pas le fuseau horaire : on le demande).
func feveLocal(t time.Time) time.Time {
	min := js.Global().Get("Date").New().Call("getTimezoneOffset").Int()
	return t.UTC().Add(-time.Duration(min) * time.Minute)
}
