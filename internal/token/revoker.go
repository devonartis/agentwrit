// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

// Revoker allows TknSvc to revoke and check revocation without importing the revoke package.
// This breaks the circular dependency: TknSvc -> Revoker (interface) <- RevSvc (implementation).
type Revoker interface {
	// RevokeByJTI returns an error matching ErrTokenRevoked when the token was
	// already revoked, so of several renewals of one token only one goes on.
	RevokeByJTI(jti string) error
	IsRevoked(claims *TknClaims) bool
	// CanceledTasks names the canceled tasks that cover the token, for the audit
	// log only. Empty when something else stopped it.
	CanceledTasks(claims *TknClaims) []string
}
