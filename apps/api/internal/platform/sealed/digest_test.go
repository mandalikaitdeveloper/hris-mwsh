package sealed

import (
	"bytes"
	"encoding/hex"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
)

var (
	companyA = uuid.MustParse("0194a000-0000-7000-8000-00000000000a")
	companyB = uuid.MustParse("0194a000-0000-7000-8000-00000000000b")
	number   = Number{CompanyID: companyA, Kind: "nik", Value: "0000000000000001"}
)

func newDigester(t *testing.T, key []byte) *Digester {
	t.Helper()
	digester, err := NewDigester(key)
	require.NoError(t, err)
	return digester
}

// The database keeps digests, so the bytes must never change. The expected value comes from openssl:
// printf '%s' '0194a000-0000-7000-8000-00000000000a3:nik0000000000000001' |
// openssl dgst -sha256 -mac HMAC -macopt hexkey:<01, 32 times>
func TestTheDigestOfANumberNeverChanges(t *testing.T) {
	digest := newDigester(t, keyOne).Digest(number)
	require.Equal(t, "2191f7c770958214dcae3c571bf346cc097d12a8a8d1ad47aa09f1c34b50c7a0", hex.EncodeToString(digest))
}

func TestAnotherInputOrKeyGivesAnotherDigest(t *testing.T) {
	digest := newDigester(t, keyOne).Digest(number)
	for name, other := range map[string]Number{
		"other company": {CompanyID: companyB, Kind: number.Kind, Value: number.Value},
		"other kind":    {CompanyID: companyA, Kind: "npwp", Value: number.Value},
		"other number":  {CompanyID: companyA, Kind: number.Kind, Value: "0000000000000002"},
	} {
		require.NotEqual(t, digest, newDigester(t, keyOne).Digest(other), name)
	}
	require.NotEqual(t, digest, newDigester(t, keyTwo).Digest(number), "other key")
}

// The same letters split at another border are another input, whatever signs a part holds.
func TestAShiftedBorderGivesAnotherDigest(t *testing.T) {
	digester := newDigester(t, keyOne)
	for name, pair := range map[string][2]Number{
		"letters":     {{companyA, "bank", "a1"}, {companyA, "banka", "1"}},
		"empty kind":  {{companyA, "", "nik1"}, {companyA, "nik", "1"}},
		"zero byte":   {{companyA, "a", "\x00b"}, {companyA, "a\x00", "b"}},
		"own border":  {{companyA, "a", "1:b"}, {companyA, "a1:", "b"}},
		"two lengths": {{companyA, "1", ":x"}, {companyA, "", "1:x"}},
	} {
		require.NotEqual(t, digester.Digest(pair[0]), digester.Digest(pair[1]), name)
	}
}

func TestNewDigesterRefusesAShortKey(t *testing.T) {
	for _, key := range [][]byte{nil, keyOne[:31]} {
		_, err := NewDigester(key)
		require.Error(t, err)
	}
}

func TestTheDigesterKeepsItsOwnKey(t *testing.T) {
	key := bytes.Clone(keyOne)
	digester := newDigester(t, key)
	before := digester.Digest(number)
	key[0] ^= 1
	require.Equal(t, before, digester.Digest(number))
}
