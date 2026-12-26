//go:build !js

package main

import "time"

// feveLocal : l'heure de chez soi.
func feveLocal(t time.Time) time.Time { return t.Local() }
