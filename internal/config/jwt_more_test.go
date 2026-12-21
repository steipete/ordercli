package config

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func TestConfig_Deliveroo(t *testing.T) {
	cfg := New()
	d := cfg.Deliveroo()
	if d == nil {
		t.Fatalf("expected deliveroo config")
	}
	d.Market = "uk"
	if cfg.Providers.Deliveroo == nil || cfg.Providers.Deliveroo.Market != "uk" {
		t.Fatalf("unexpected: %#v", cfg)
	}
}

func TestFoodoraConfig_AccessTokenExpiresAt(t *testing.T) {
	payload := map[string]any{"exp": float64(123)}
	b, _ := json.Marshal(payload)
	tok := "x." + base64.RawURLEncoding.EncodeToString(b) + ".y"

	c := FoodoraConfig{AccessToken: tok}
	exp, ok := c.AccessTokenExpiresAt()
	if !ok || exp.Unix() != 123 {
		t.Fatalf("exp=%v ok=%v", exp, ok)
	}
}

func TestJWTExpiry_BadInputs(t *testing.T) {
	if _, ok := jwtExpiry(""); ok {
		t.Fatalf("expected false")
	}
	if _, ok := jwtExpiry("nope"); ok {
		t.Fatalf("expected false")
	}
	if _, ok := jwtExpiry("a.b.c"); ok {
		t.Fatalf("expected false")
	}
}

func TestFoodoraConfig_TokenLikelyExpired_UsesJWT(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	payload := map[string]any{"exp": float64(now.Add(10 * time.Minute).Unix())}
	b, _ := json.Marshal(payload)
	tok := "x." + base64.RawURLEncoding.EncodeToString(b) + ".y"

	c := FoodoraConfig{AccessToken: tok}
	if c.TokenLikelyExpired(now) {
		t.Fatalf("expected not expired")
	}
}
