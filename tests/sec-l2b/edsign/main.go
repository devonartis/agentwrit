// Package main provides an Ed25519 keypair/signature helper for the
// regression scripts (tests/sec-l2b/integration.sh, tests/f00/regression.sh).
// It plays the agent: it signs the registration nonce and, since P0-2, keeps
// the agent's key so the scripts can prove it on renew, release and delegate.
// Stdlib only — matches the project rule that all crypto is Go stdlib.
//
// Usage:
//
//	./edsign <hex-encoded-nonce>
//	    Throw-away key. Output (JSON on stdout):
//	    {"public_key":"<base64>","signature":"<base64>"}
//
//	./edsign -key FILE <hex-encoded-nonce>
//	    Same output; the key's 32-byte seed is also saved to FILE (mode 0600).
//	    An existing FILE is never overwritten: the run fails instead, so a
//	    script cannot lose an agent's key by mistake.
//
//	./edsign -key FILE -proof METHOD URL TOKEN_FILE
//	    Prints a key proof (DPoP header value, see docs/api.md "Key proof")
//	    for one call: METHOD and URL of the request, signed with the key in
//	    FILE, bound to the access token read from TOKEN_FILE. The token comes
//	    from a file, not the command line, so it never shows in a process list.
//
// Exit codes: 0 on success, 2 on argument error, 3 on crypto/encoding/file error.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	const usage = "usage: edsign [-key FILE] <hex-nonce> | edsign -key FILE -proof METHOD URL TOKEN_FILE"
	switch {
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		return register(args[0], "", stdout, stderr)
	// File paths come from the regression script that runs this tool (the
	// test operator's own command line), never from a network caller. They
	// are cleaned once here so every file call below sees a normalized path.
	case len(args) == 3 && args[0] == "-key":
		return register(args[2], filepath.Clean(args[1]), stdout, stderr)
	case len(args) == 6 && args[0] == "-key" && args[2] == "-proof":
		return proof(filepath.Clean(args[1]), args[3], args[4], filepath.Clean(args[5]), stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

// register signs the nonce with a new key; with keyFile set it saves the seed.
func register(nonceHex, keyFile string, stdout, stderr io.Writer) int {
	nonce, err := hex.DecodeString(nonceHex)
	if err != nil {
		fmt.Fprintf(stderr, "bad hex nonce: %v\n", err)
		return 3
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintf(stderr, "keygen failed: %v\n", err)
		return 3
	}
	if keyFile != "" {
		// O_EXCL: refuse to replace a key that an agent may still need.
		f, err := os.OpenFile(keyFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			fmt.Fprintf(stderr, "cannot create key file: %v\n", err)
			return 3
		}
		if _, err := f.Write(priv.Seed()); err != nil {
			f.Close()
			fmt.Fprintf(stderr, "cannot write key file: %v\n", err)
			return 3
		}
		if err := f.Close(); err != nil {
			fmt.Fprintf(stderr, "cannot write key file: %v\n", err)
			return 3
		}
	}
	out := struct {
		PublicKey string `json:"public_key"`
		Signature string `json:"signature"`
	}{
		PublicKey: base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, nonce)),
	}
	if err := json.NewEncoder(stdout).Encode(out); err != nil {
		fmt.Fprintf(stderr, "encode failed: %v\n", err)
		return 3
	}
	return 0
}

// proof prints a DPoP key proof built the way docs/api.md describes it, so
// the regression scripts exercise the same format real clients send.
func proof(keyFile, method, url, tokenFile string, stdout, stderr io.Writer) int {
	seed, err := os.ReadFile(keyFile)
	if err != nil || len(seed) != ed25519.SeedSize {
		fmt.Fprintln(stderr, "cannot read a 32-byte key seed from the key file")
		return 3
	}
	tokBytes, err := os.ReadFile(tokenFile)
	if err != nil {
		fmt.Fprintln(stderr, "cannot read the token file")
		return 3
	}
	tok := strings.TrimSpace(string(tokBytes))
	priv := ed25519.NewKeyFromSeed(seed)
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		fmt.Fprintln(stderr, "cannot derive the public key")
		return 3
	}
	enc := base64.RawURLEncoding

	header, err := json.Marshal(map[string]any{
		"typ": "dpop+jwt",
		"alg": "EdDSA",
		"jwk": map[string]string{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   enc.EncodeToString(pub),
		},
	})
	if err != nil {
		fmt.Fprintf(stderr, "encode failed: %v\n", err)
		return 3
	}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		fmt.Fprintf(stderr, "random failed: %v\n", err)
		return 3
	}
	ath := sha256.Sum256([]byte(tok))
	payload, err := json.Marshal(map[string]any{
		"jti": hex.EncodeToString(jti),
		"htm": method,
		"htu": url,
		"iat": time.Now().Unix(),
		"ath": enc.EncodeToString(ath[:]),
	})
	if err != nil {
		fmt.Fprintf(stderr, "encode failed: %v\n", err)
		return 3
	}
	input := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	fmt.Fprintln(stdout, input+"."+enc.EncodeToString(ed25519.Sign(priv, []byte(input))))
	return 0
}
