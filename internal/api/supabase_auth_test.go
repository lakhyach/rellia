package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSupabaseJWTVerification(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const kid = "test-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"keys": []map[string]string{{
			"kty": "EC", "crv": "P-256", "alg": "ES256", "kid": kid, "use": "sig",
			"x": base64.RawURLEncoding.EncodeToString(key.X.FillBytes(make([]byte, 32))),
			"y": base64.RawURLEncoding.EncodeToString(key.Y.FillBytes(make([]byte, 32))),
		}}})
	}))
	defer server.Close()
	verifier, err := newSupabaseVerifier(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	sub := uuid.NewString()
	token := signedTestJWT(t, key, kid, map[string]any{
		"sub": sub, "iss": server.URL + "/auth/v1", "aud": "authenticated", "role": "authenticated", "exp": time.Now().Add(time.Minute).Unix(),
	})
	got, err := verifier.tenant(t.Context(), token)
	if err != nil || got != sub {
		t.Fatalf("tenant() = %q, %v; want %q", got, err, sub)
	}
	if _, err := verifier.tenant(t.Context(), token+"x"); err == nil {
		t.Fatal("tampered token accepted")
	}
}

func signedTestJWT(t *testing.T, key *ecdsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": kid, "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	part := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(part))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	sig := append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)
	return fmt.Sprintf("%s.%s", part, base64.RawURLEncoding.EncodeToString(sig))
}

func TestSupabaseProjectURLMustBeHTTPS(t *testing.T) {
	for _, raw := range []string{"", "file:///tmp/x", "https://example.test/path", "https://user:pass@example.test"} {
		if _, err := newSupabaseVerifier(raw); err == nil {
			t.Errorf("newSupabaseVerifier(%q) accepted", raw)
		}
	}
	if _, err := newSupabaseVerifier("http://127.0.0.1:9999"); err != nil {
		t.Fatalf("local test URL rejected unexpectedly: %v", err)
	}
}
