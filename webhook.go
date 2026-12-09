// 17TRACK Webhook SHA-256 signature verification helper.

package api17track

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// VerifyWebhookSignature verifies the 17TRACK webhook "sign" HTTP header in constant time.
// Formula: sha256(string(rawBody) + "/" + secretKey) as lowercase hex.
func VerifyWebhookSignature(rawBody []byte, signature string, secretKey string) bool {
	sig := strings.ToLower(strings.TrimSpace(signature))
	if len(sig) != 64 || secretKey == "" {
		return false
	}
	received, err := hex.DecodeString(sig)
	if err != nil || len(received) != sha256.Size {
		return false
	}
	h := sha256.New()
	_, _ = h.Write(rawBody)
	_, _ = h.Write([]byte("/"))
	_, _ = h.Write([]byte(secretKey))
	expected := h.Sum(nil)
	return subtle.ConstantTimeCompare(expected, received) == 1
}
