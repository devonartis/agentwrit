package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// regOut is the registration output of edsign: what /v1/register needs.
type regOut struct {
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

func runEdsign(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestEdsign(t *testing.T) {
	nonce := strings.Repeat("ab", 32)
	nonceBytes, _ := hex.DecodeString(nonce)

	t.Run("plain nonce mode unchanged", func(t *testing.T) {
		out, _, code := runEdsign(t, nonce)
		if code != 0 {
			t.Fatalf("exit %d", code)
		}
		var r regOut
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("output is not the registration JSON: %v", err)
		}
		pub, _ := base64.StdEncoding.DecodeString(r.PublicKey)
		sig, _ := base64.StdEncoding.DecodeString(r.Signature)
		if !ed25519.Verify(pub, nonceBytes, sig) {
			t.Fatal("signature does not verify over the nonce bytes")
		}
	})

	t.Run("key file saved 0600 and never overwritten", func(t *testing.T) {
		keyFile := filepath.Join(t.TempDir(), "agent.key")
		out, _, code := runEdsign(t, "-key", keyFile, nonce)
		if code != 0 {
			t.Fatalf("exit %d", code)
		}
		info, err := os.Stat(keyFile)
		if err != nil {
			t.Fatalf("key file not written: %v", err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("key file mode = %o, want 600", info.Mode().Perm())
		}
		var r regOut
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("bad output: %v", err)
		}
		seed, _ := os.ReadFile(keyFile)
		priv := ed25519.NewKeyFromSeed(seed)
		if base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)) != r.PublicKey {
			t.Fatal("saved key is not the key that signed the nonce")
		}
		if _, _, code := runEdsign(t, "-key", keyFile, nonce); code == 0 {
			t.Fatal("second run overwrote an existing key file")
		}
		after, _ := os.ReadFile(keyFile)
		if !bytes.Equal(seed, after) {
			t.Fatal("key file changed")
		}
	})

	t.Run("proof mode passes the broker's checker", func(t *testing.T) {
		dir := t.TempDir()
		keyFile := filepath.Join(dir, "agent.key")
		if _, _, code := runEdsign(t, "-key", keyFile, nonce); code != 0 {
			t.Fatalf("register-mode exit %d", code)
		}
		seed, _ := os.ReadFile(keyFile)
		priv := ed25519.NewKeyFromSeed(seed)
		tok := "header.payload.signature-of-a-test-token"
		tokFile := filepath.Join(dir, "token")
		if err := os.WriteFile(tokFile, []byte(tok+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		out, _, code := runEdsign(t, "-key", keyFile, "-proof", "POST", "http://localhost:8080/v1/token/renew", tokFile)
		if code != 0 {
			t.Fatalf("proof-mode exit %d", code)
		}
		proof := strings.TrimSpace(out)

		req := httptest.NewRequest("POST", "http://broker.test/v1/token/renew", nil)
		req.Header.Set(authz.ProofHeader, proof)
		claims := &token.TknClaims{Sub: "agent", Cnf: &token.Cnf{Jkt: token.Thumbprint(priv.Public().(ed25519.PublicKey))}}
		checker := authz.NewKeyProofChecker(store.NewSqlStore(), nil, time.Now, authz.LocalAddress("http", "8080"))
		if err := checker.Check(req, claims, tok); err != nil {
			t.Fatalf("broker refused the edsign proof: %v", err)
		}
	})

	t.Run("proof mode needs an existing key file", func(t *testing.T) {
		dir := t.TempDir()
		tokFile := filepath.Join(dir, "token")
		_ = os.WriteFile(tokFile, []byte("t"), 0o600)
		if _, _, code := runEdsign(t, "-key", filepath.Join(dir, "missing.key"), "-proof", "POST", "http://x/v1/token/renew", tokFile); code == 0 {
			t.Fatal("proof made without a key file")
		}
	})

	t.Run("bad arguments exit 2", func(t *testing.T) {
		for _, args := range [][]string{{}, {"-key"}, {"-key", "f", "-proof", "POST"}} {
			if _, _, code := runEdsign(t, args...); code != 2 {
				t.Errorf("args %q: exit %d, want 2", args, code)
			}
		}
	})
}
