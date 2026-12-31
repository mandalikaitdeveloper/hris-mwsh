package auth

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTokenIsRandomURLSafeTextWithItsSHA256Hash(t *testing.T) {
	token, hash := newToken()
	raw, err := base64.RawURLEncoding.DecodeString(token)
	require.NoError(t, err)
	require.Len(t, raw, 32)

	sum := sha256.Sum256([]byte(token))
	require.Equal(t, sum[:], hash)
	require.Equal(t, hash, hashToken(token))

	other, _ := newToken()
	require.NotEqual(t, token, other)
}

func TestSecretHidesItsValue(t *testing.T) {
	const value = "rahasia-contoh"
	secret := Secret(value)
	body := struct{ Password Secret }{secret}

	var logged bytes.Buffer
	for _, handler := range []slog.Handler{slog.NewJSONHandler(&logged, nil), slog.NewTextHandler(&logged, nil)} {
		slog.New(handler).Info("sign in", "secret", secret, "body", body, "pointer", &body)
	}
	encoded, err := json.Marshal(body)
	require.NoError(t, err)

	for _, out := range []string{logged.String(), string(encoded), fmt.Sprintf("%v %+v %#v %s %q", secret, body, body, secret, secret)} {
		require.NotContains(t, out, value)
	}
}

func TestSecretDecodesFromJSONAsText(t *testing.T) {
	var body struct{ Password Secret }
	require.NoError(t, json.Unmarshal([]byte(`{"Password":"rahasia-contoh"}`), &body))
	require.Equal(t, "rahasia-contoh", string(body.Password))
}
