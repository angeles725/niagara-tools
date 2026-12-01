package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Fingerprint is the HMAC-SHA256 of a secret under the per-process random signing secret of the
// tokens, as hex. A plan folds it into its hash, so a token refuses when the secret changed
// between the dry run and the execution, and nothing about the secret can be derived from the
// hash offline: the signing secret never leaves the process. It is never shown, journaled or
// audited.
func (t *Tokens) Fingerprint(secret []byte) string {
	h := hmac.New(sha256.New, t.key)
	h.Write([]byte("secret-fingerprint\x00"))
	h.Write(secret)
	return hex.EncodeToString(h.Sum(nil))
}
