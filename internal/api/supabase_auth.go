package api

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type supabaseVerifier struct {
	issuer string
	client *http.Client
	mu     sync.Mutex
	keys   map[string]*ecdsa.PublicKey
	loaded time.Time
}

func newSupabaseVerifier(projectURL string) (*supabaseVerifier, error) {
	projectURL = strings.TrimRight(strings.TrimSpace(projectURL), "/")
	u, parseErr := url.Parse(projectURL)
	if parseErr != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
		return nil, errors.New("Supabase project URL must use HTTPS")
	}
	return &supabaseVerifier{issuer: projectURL + "/auth/v1", client: &http.Client{Timeout: 5 * time.Second}}, nil
}

func (v *supabaseVerifier) publicKeys(ctx context.Context) (map[string]*ecdsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.keys) != 0 && time.Since(v.loaded) < time.Hour {
		return v.keys, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.issuer+"/.well-known/jwks.json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch Supabase signing keys: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Supabase signing keys returned HTTP %d", resp.StatusCode)
	}
	var doc struct {
		Keys []struct{ Kty, Crv, X, Y, Kid, Alg string } `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode Supabase signing keys: %w", err)
	}
	keys := map[string]*ecdsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "EC" || k.Crv != "P-256" || (k.Alg != "" && k.Alg != "ES256") || k.Kid == "" {
			continue
		}
		x, ex := base64.RawURLEncoding.DecodeString(k.X)
		y, ey := base64.RawURLEncoding.DecodeString(k.Y)
		if ex != nil || ey != nil {
			continue
		}
		px, py := new(big.Int).SetBytes(x), new(big.Int).SetBytes(y)
		if !elliptic.P256().IsOnCurve(px, py) {
			continue
		}
		keys[k.Kid] = &ecdsa.PublicKey{Curve: elliptic.P256(), X: px, Y: py}
	}
	if len(keys) == 0 {
		return nil, errors.New("no supported ES256 signing keys found")
	}
	v.keys, v.loaded = keys, time.Now()
	return keys, nil
}

func (v *supabaseVerifier) tenant(ctx context.Context, token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed JWT")
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", errors.New("malformed JWT header")
	}
	var header struct{ Alg, Kid string }
	if json.Unmarshal(hb, &header) != nil || header.Alg != "ES256" || header.Kid == "" {
		return "", errors.New("unsupported JWT signing algorithm")
	}
	keys, err := v.publicKeys(ctx)
	if err != nil {
		return "", err
	}
	key := keys[header.Kid]
	if key == nil {
		v.mu.Lock()
		v.loaded = time.Time{}
		v.mu.Unlock()
		keys, err = v.publicKeys(ctx)
		if err != nil {
			return "", err
		}
		key = keys[header.Kid]
	}
	if key == nil {
		return "", errors.New("unknown JWT signing key")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != 64 {
		return "", errors.New("malformed ES256 signature")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(key, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		return "", errors.New("invalid JWT signature")
	}
	pb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", errors.New("malformed JWT claims")
	}
	var c struct {
		Sub  string          `json:"sub"`
		Iss  string          `json:"iss"`
		Role string          `json:"role"`
		Aud  json.RawMessage `json:"aud"`
		Exp  int64           `json:"exp"`
	}
	if json.Unmarshal(pb, &c) != nil || c.Iss != v.issuer || c.Exp <= time.Now().Unix() || c.Role != "authenticated" {
		return "", errors.New("invalid or expired JWT claims")
	}
	var aud string
	_ = json.Unmarshal(c.Aud, &aud)
	if aud != "authenticated" {
		var list []string
		_ = json.Unmarshal(c.Aud, &list)
		ok := false
		for _, a := range list {
			if a == "authenticated" {
				ok = true
			}
		}
		if !ok {
			return "", errors.New("JWT audience is not authenticated")
		}
	}
	id, err := uuid.Parse(c.Sub)
	if err != nil || id == uuid.Nil {
		return "", errors.New("JWT subject is not a user UUID")
	}
	return id.String(), nil
}
