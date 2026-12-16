// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"errors"
	"net/http"

	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/token"
)

// KeyProof checks the proof of the agent's key on renew, release and
// delegate (P0-2). Satisfied by authz.KeyProofChecker, which audits its own
// refusals; tests may pass a fake.
type KeyProof interface {
	Check(r *http.Request, claims *token.TknClaims, tokenStr string) error
}

// errNoKeyChecker: a handler was built without a checker. A token bound to
// a key is then refused rather than accepted unchecked (P0-2, O5).
var errNoKeyChecker = errors.New("no key-proof checker configured")

// keyProofDetail is the one text for every proof refusal on every route, so
// a caller cannot tell which check failed; the audit entry has the reason.
const keyProofDetail = "proof of the agent's key is missing or invalid"

// requireKeyProof is called by RenewHdl, ReleaseHdl and DelegHdl after ValMw
// and their own owner checks, before anything changes.
//
// It returns authz.ErrNoKeyBinding, writing nothing, when the token names no
// key (operator and app tokens, agent tokens from before P0-2); each route
// decides what that means (D4). It returns nil when the proof is good. Any
// other error means the 401 has already been written: the token is not
// cancelled or changed, so a thief cannot lock the real agent out.
func requireKeyProof(w http.ResponseWriter, r *http.Request, kp KeyProof, claims *token.TknClaims) error {
	if claims == nil || claims.Cnf == nil {
		return authz.ErrNoKeyBinding
	}
	if kp == nil {
		obs.Warn("KEYPROOF", "hdl", "key proof refused: no checker configured", "route="+r.URL.Path)
		writeKeyProofRefused(w, r)
		return errNoKeyChecker
	}
	err := kp.Check(r, claims, authz.TokenFromRequest(r))
	if err == nil || errors.Is(err, authz.ErrNoKeyBinding) {
		return err
	}
	writeKeyProofRefused(w, r)
	return err
}

// writeKeyProofRefused writes the 401 for any proof failure (1d): the
// WWW-Authenticate header RFC 9449 section 7.1 names, so a DPoP client
// knows to send a proof, and the usual problem body with error_code
// invalid_key_proof.
func writeKeyProofRefused(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `DPoP error="invalid_dpop_proof"`)
	problemdetails.WriteProblemExtended(r.Context(), w, http.StatusUnauthorized, "unauthorized",
		keyProofDetail, r.URL.Path, "invalid_key_proof", "")
}
