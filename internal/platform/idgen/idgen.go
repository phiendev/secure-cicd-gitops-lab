package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// Generator creates random 128-bit identifiers.
type Generator struct{}

func (Generator) NewID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(fmt.Sprintf("generate id: %v", err))
	}
	return hex.EncodeToString(buf[:])
}
