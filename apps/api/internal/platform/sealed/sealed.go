// Package sealed encrypts a value that the database keeps and the API must read again, for example the secret
// of a second factor. A sealed value opens only with its key and only at the place that it was sealed for.
package sealed

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
)

const keyBytes = 32 // AES-256; a shorter key would silently select a weaker cipher

// ErrNotOpened is the one answer for a changed value, another place, and an unknown key number.
var ErrNotOpened = errors.New("sealed value does not open")

// Place names where a value is stored. A value that somebody copies to another place does not open there.
type Place struct {
	Table, Column, ID string
}

// additionalData ends each part with a zero byte, which no name and no id holds, so two places never give the same
// bytes.
func (p Place) additionalData() []byte {
	return []byte(p.Table + "\x00" + p.Column + "\x00" + p.ID + "\x00")
}

// Box seals with the current key and opens with each key that it holds, so a key can be replaced while old rows
// still open.
type Box struct {
	current byte
	keys    map[byte]cipher.AEAD
}

// New takes the keys by their number. Each key has 32 bytes. An error never holds a key.
func New(current byte, keys map[byte][]byte) (*Box, error) {
	box := &Box{current: current, keys: make(map[byte]cipher.AEAD, len(keys))}
	for number, key := range keys {
		aead, err := newAEAD(key)
		if err != nil {
			return nil, fmt.Errorf("key number %d: %w", number, err)
		}
		box.keys[number] = aead
	}
	if _, ok := box.keys[current]; !ok {
		return nil, fmt.Errorf("current key number %d has no key", current)
	}
	return box, nil
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	if len(key) != keyBytes {
		return nil, fmt.Errorf("a key needs %d bytes, got %d", keyBytes, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}
	// The AEAD draws a random nonce for each value and puts it in front of the ciphertext.
	return cipher.NewGCMWithRandomNonce(block)
}

// Seal returns the number of the current key, the nonce, and the ciphertext with its tag.
func (b *Box) Seal(plain []byte, at Place) []byte {
	//nolint:gosec // G407 reads the first argument as a fixed nonce: it is the output prefix, and the nonce is random
	return b.keys[b.current].Seal([]byte{b.current}, nil, plain, at.additionalData())
}

// Open returns the plain value, or ErrNotOpened.
func (b *Box) Open(value []byte, at Place) ([]byte, error) {
	if len(value) == 0 {
		return nil, ErrNotOpened
	}
	aead, ok := b.keys[value[0]]
	if !ok {
		return nil, ErrNotOpened
	}
	plain, err := aead.Open(nil, nil, value[1:], at.additionalData())
	if err != nil {
		return nil, ErrNotOpened
	}
	return plain, nil
}
