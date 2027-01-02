package sealed

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strconv"
	"uuid"
)

// Number is a value that is stored sealed and must still be found. Value is normalized by the caller, because only
// the owner of a kind knows which signs do not matter.
type Number struct {
	CompanyID uuid.UUID
	Kind      string
	Value     string
}

// message writes the length in front of the kind. The id has a fixed length and the value is the rest, so two
// different numbers never give the same bytes, whatever signs they hold.
func (n Number) message() []byte {
	return []byte(n.CompanyID.String() + strconv.Itoa(len(n.Kind)) + ":" + n.Kind + n.Value)
}

// Digester finds equal numbers without opening them: a sealed value differs each time, its digest does not. The
// digest needs a key, because there are few enough identity numbers to try them all against a plain hash.
type Digester struct {
	key []byte
}

// NewDigester takes a key of at least 32 bytes. An error never holds the key.
func NewDigester(key []byte) (*Digester, error) {
	if len(key) < keyBytes {
		return nil, fmt.Errorf("a digest key needs at least %d bytes, got %d", keyBytes, len(key))
	}
	return &Digester{key: bytes.Clone(key)}, nil
}

// Digest returns 32 bytes. The Company is a part of them, so equal numbers of two Companies cannot be matched.
func (d *Digester) Digest(n Number) []byte {
	mac := hmac.New(sha256.New, d.key)
	_, _ = mac.Write(n.message()) // a hash never fails to write
	return mac.Sum(nil)
}
