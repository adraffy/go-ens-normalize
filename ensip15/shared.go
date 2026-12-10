package ensip15

import (
	"sync"
)

var shared = sync.OnceValue(New)

// Shared returns the singleton normalizer, decoded on first use.
func Shared() *ENSIP15 {
	return shared()
}

// Normalize is Shared().Normalize, but panics on an invalid name.
func Normalize(name string) string {
	s, err := Shared().Normalize(name)
	if err != nil {
		panic(err)
	}
	return s
}

// Beautify is Shared().Beautify, but panics on an invalid name.
func Beautify(name string) string {
	s, err := Shared().Beautify(name)
	if err != nil {
		panic(err)
	}
	return s
}
