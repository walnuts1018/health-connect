package graph

import (
	"context"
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
		ttl           int
		code          int
	}{{issuer, "health", "owner", 60, 200}, {issuer, "health", "other", 60, 403}, {issuer, "other", "owner", 60, 401}, {"https://other.example", "health", "owner", 60, 401}, {issuer, "health", "owner", -60, 401}} {
		b, _ := json.Marshal(map[string]any{"iss": tc.iss, "sub": tc.sub, "aud": tc.aud, "exp": time.Now().Unix() + int64(tc.ttl)})
		obj, err := signer.Sign(b)
		if err != nil {
			t.Fatal(err)
		}
		token, err := obj.CompactSerialize()
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(context.Background(), "POST", "/graphql", strings.NewReader(`{"query":"{ __typename }"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.code || w.Code == 200 && !strings.Contains(w.Body.String(), `"__typename":"Query"`) {
			t.Errorf("unexpected status %d for %v", w.Code, tc)
		}
	}
}
