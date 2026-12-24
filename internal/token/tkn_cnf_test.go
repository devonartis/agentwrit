// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
)

// P0-2: an agent token names the agent's registered key in cnf.jkt (RFC 7800
// confirmation claim, RFC 7638 thumbprint), so renew, release and delegate
// can demand a proof made with that key.

func TestThumbprint(t *testing.T) {
	// RFC 8037 appendix A.3: the thumbprint of the A.2 public key.
	x, err := base64.RawURLEncoding.DecodeString("11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo")
	if err != nil {
		t.Fatalf("decode vector: %v", err)
	}
	cases := []struct {
		name string
		pub  ed25519.PublicKey
		want string
	}{
		{"RFC 8037 A.3 vector", ed25519.PublicKey(x), "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Thumbprint(tc.pub); got != tc.want {
				t.Errorf("Thumbprint = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestThumbprint_MatchesBrokerKid(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())
	if got := Thumbprint(pub); got != svc.Kid() {
		t.Errorf("Thumbprint(pub) = %q, Kid() = %q; want the same computation", got, svc.Kid())
	}
}

func TestIssueCnf(t *testing.T) {
	svc := sessionCfgSvc(t, 120)
	cases := []struct {
		name string
		cnf  *Cnf
	}{
		{"agent token with cnf", &Cnf{Jkt: "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"}},
		{"operator or app token without cnf", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, Cnf: tc.cnf})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			v, err := svc.Verify(resp.AccessToken)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			payload, _ := base64.RawURLEncoding.DecodeString(strings.SplitN(resp.AccessToken, ".", 3)[1])
			if tc.cnf == nil {
				if resp.Claims.Cnf != nil || v.Cnf != nil {
					t.Errorf("cnf = %+v / %+v, want none", resp.Claims.Cnf, v.Cnf)
				}
				if strings.Contains(string(payload), `"cnf"`) {
					t.Errorf("payload carries a cnf key: %s", payload)
				}
				return
			}
			if resp.Claims.Cnf == nil || resp.Claims.Cnf.Jkt != tc.cnf.Jkt {
				t.Errorf("issued cnf = %+v, want %+v", resp.Claims.Cnf, tc.cnf)
			}
			if v.Cnf == nil || v.Cnf.Jkt != tc.cnf.Jkt {
				t.Errorf("verified cnf = %+v, want %+v", v.Cnf, tc.cnf)
			}
			if !strings.Contains(string(payload), `"cnf":{"jkt":"`+tc.cnf.Jkt+`"}`) {
				t.Errorf("payload does not carry cnf.jkt: %s", payload)
			}
		})
	}
}

func TestRenewCarriesCnf(t *testing.T) {
	svc := sessionCfgSvc(t, 120)
	svc.SetRevoker(&mockRevoker{})
	jkt := "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"
	issued, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, StartSession: true, Cnf: &Cnf{Jkt: jkt}})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	renewed, err := svc.Renew(issued.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	c := renewed.Claims
	if c.Cnf == nil || c.Cnf.Jkt != jkt {
		t.Errorf("renewed cnf = %+v, want jkt %q", c.Cnf, jkt)
	}
	if c.Sid != issued.Claims.Sid || c.SessionExp != issued.Claims.SessionExp {
		t.Errorf("renewed sid/session_exp %q/%d, want %q/%d", c.Sid, c.SessionExp, issued.Claims.Sid, issued.Claims.SessionExp)
	}
}

// ADR 031: the token names the app, renewal keeps it, and a token without it
// gets none (the JSON key is then absent, not empty).
func TestAppIdClaim(t *testing.T) {
	for _, appID := range []string{"app-a", ""} {
		t.Run("app="+appID, func(t *testing.T) {
			svc := sessionCfgSvc(t, 120)
			svc.SetRevoker(&mockRevoker{})
			issued, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, StartSession: true, AppId: appID})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			renewed, err := svc.Renew(issued.AccessToken, 0)
			if err != nil {
				t.Fatalf("Renew: %v", err)
			}
			for name, tok := range map[string]string{"issued": issued.AccessToken, "renewed": renewed.AccessToken} {
				payload, err := base64.RawURLEncoding.DecodeString(strings.Split(tok, ".")[1])
				if err != nil {
					t.Fatal(err)
				}
				if got, want := strings.Contains(string(payload), `"app_id":"app-a"`), appID != ""; got != want {
					t.Errorf("%s payload names the app = %v, want %v: %s", name, got, want, payload)
				}
				if appID == "" && strings.Contains(string(payload), "app_id") {
					t.Errorf("%s payload has an empty app_id: %s", name, payload)
				}
			}
		})
	}
}
