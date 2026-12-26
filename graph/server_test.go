package graph

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/stephenafamo/bob"
)

func TestOwner(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const issuer = "https://issuer.example"
	v := oidc.NewVerifier(issuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, &oidc.Config{ClientID: "health"})
	h := secured(bob.DB{}, "owner", v)
	for _, tc := range []struct {
		iss, aud, sub string
		roles         map[string]any
		ttl           int
		code          int
	}{
		{issuer, "health", "owner", map[string]any{"health-connect-owner": map[string]any{}}, 60, 200},
		{issuer, "health", "owner", nil, 60, 403},
		{issuer, "health", "owner", map[string]any{"other-role": map[string]any{}}, 60, 403},
		{issuer, "health", "other", map[string]any{"health-connect-owner": map[string]any{}}, 60, 403},
		{issuer, "other", "owner", map[string]any{"health-connect-owner": map[string]any{}}, 60, 401},
		{"https://other.example", "health", "owner", map[string]any{"health-connect-owner": map[string]any{}}, 60, 401},
		{issuer, "health", "owner", map[string]any{"health-connect-owner": map[string]any{}}, -60, 401},
	} {
		payload := map[string]any{"iss": tc.iss, "sub": tc.sub, "aud": tc.aud, "exp": time.Now().Unix() + int64(tc.ttl)}
		if tc.roles != nil {
			payload["urn:zitadel:iam:org:project:roles"] = tc.roles
		}
		b, _ := json.Marshal(payload)
		obj, err := signer.Sign(b)
		if err != nil {
			t.Fatal(err)
		}
		token, err := obj.CompactSerialize()
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(t.Context(), "POST", "/graphql", strings.NewReader(`{"query":"{ __typename }"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.code || w.Code == 200 && !strings.Contains(w.Body.String(), `"__typename":"Query"`) {
			t.Errorf("unexpected status %d for %v", w.Code, tc)
		}
	}

	hrCtx := WithCallerRoles(t.Context(), false, map[string]struct{}{"read:heart_rates": {}})
	hrReq := httptest.NewRequestWithContext(hrCtx, "POST", "/graphql", strings.NewReader(`{"query":"{ weight_measurements(limit: 1) { record_id } }"}`))
	hrReq.Header.Set("Content-Type", "application/json")
	hrRes := httptest.NewRecorder()
	Handler(bob.DB{}).ServeHTTP(hrRes, hrReq)
	if !strings.Contains(hrRes.Body.String(), "forbidden") {
		t.Errorf("expected forbidden for read:heart_rates querying weight_measurements, got: %s", hrRes.Body.String())
	}
}
