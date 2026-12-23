// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// RemoteKeyProof checks the agent's proof for a request an outside service
// received (P2-1). Satisfied by authz.KeyProofChecker.
type RemoteKeyProof interface {
	CheckRemote(claims *token.TknClaims, tokenStr, proof, method, target string) error
}

// ValHdl handles POST /v1/token/validate — the token introspection endpoint.
// This is how apps (and any resource server) check whether an agent's token
// is still valid before granting access. No auth required on this endpoint
// because the token itself is the proof — the response just says valid/invalid
// with decoded claims. Revoked tokens show as invalid with no detail about why,
// preventing information leakage.
//
// P2-1: an agent token names the agent's key, so the token alone is not
// enough. The service must also pass on the proof the agent sent it, with the
// method and address it served; a copied token then gets "not valid".
type ValHdl struct {
	tknSvc   *token.TknSvc
	revSvc   *revoke.RevSvc
	keyProof RemoteKeyProof
}

// NewValHdl creates a new token validation handler. The revSvc parameter
// may be nil to disable revocation checking.
// keyProof checks key-bound tokens; nil refuses every one of them.
func NewValHdl(tknSvc *token.TknSvc, revSvc *revoke.RevSvc, keyProof RemoteKeyProof) *ValHdl {
	return &ValHdl{tknSvc: tknSvc, revSvc: revSvc, keyProof: keyProof}
}

type validateReq struct {
	Token string `json:"token"`
	// Proof, Method and URL are required when the token names a key: the DPoP
	// header the service received, and the request it received it on.
	Proof  string `json:"proof"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

type validateRespValid struct {
	Valid  bool             `json:"valid"`
	Claims *token.TknClaims `json:"claims"`
}

type validateRespInvalid struct {
	Valid bool   `json:"valid"`
	Error string `json:"error"`
	// ErrorCode is set only for a proof refusal, so a service can tell its
	// caller to send a proof.
	ErrorCode string `json:"error_code,omitempty"`
}

func (h *ValHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req validateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}
	if req.Token == "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "token field is required", r.URL.Path)
		return
	}

	claims, err := h.tknSvc.Verify(req.Token)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err != nil {
		obs.Warn("VALIDATE", "hdl", "token verification failed", "err="+err.Error(),
			"request_id="+problemdetails.GetRequestID(r.Context()))
		if encErr := json.NewEncoder(w).Encode(validateRespInvalid{
			Valid: false,
			Error: "token is invalid or expired",
		}); encErr != nil {
			obs.Warn("VALIDATE", "hdl", "failed to encode response", "err="+encErr.Error())
		}
		return
	}

	// Check revocation status after signature verification
	if h.revSvc != nil && h.revSvc.IsRevoked(claims) {
		obs.Warn("VALIDATE", "hdl", "token revoked", "sub="+claims.Sub,
			"request_id="+problemdetails.GetRequestID(r.Context()))
		if encErr := json.NewEncoder(w).Encode(validateRespInvalid{
			Valid: false,
			Error: "token is invalid or expired",
		}); encErr != nil {
			obs.Warn("VALIDATE", "hdl", "failed to encode response", "err="+encErr.Error())
		}
		return
	}

	if claims.Cnf != nil && (h.keyProof == nil ||
		h.keyProof.CheckRemote(claims, req.Token, req.Proof, req.Method, req.URL) != nil) {
		if encErr := json.NewEncoder(w).Encode(validateRespInvalid{
			Valid:     false,
			Error:     keyProofDetail,
			ErrorCode: "invalid_key_proof",
		}); encErr != nil {
			obs.Warn("VALIDATE", "hdl", "failed to encode response", "err="+encErr.Error())
		}
		return
	}

	if err := json.NewEncoder(w).Encode(validateRespValid{
		Valid:  true,
		Claims: claims,
	}); err != nil {
		obs.Warn("VALIDATE", "hdl", "failed to encode response", "err="+err.Error())
	}
}
