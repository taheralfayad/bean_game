package game

import (
	"errors"
	"testing"
	"time"
)

func TestIssueAndParse(t *testing.T) {
	manager, err := NewAuthManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewAuthManager() error = %v", err)
	}

	token, err := manager.Issue(7, 42)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if claims.GameId != 7 {
		t.Errorf("GameId = %d, want 7", claims.GameId)
	}

	playerId, err := claims.PlayerId()
	if err != nil {
		t.Fatalf("PlayerId() error = %v", err)
	}
	if playerId != 42 {
		t.Errorf("PlayerId() = %d, want 42", playerId)
	}
}

func TestParseExpired(t *testing.T) {
	manager, err := NewAuthManager("secret", time.Nanosecond)
	if err != nil {
		t.Fatalf("NewAuthManager() error = %v", err)
	}

	token, err := manager.Issue(1, 2)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := manager.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}

func TestParseWrongSecret(t *testing.T) {
	issuer, err := NewAuthManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewAuthManager() error = %v", err)
	}
	verifier, err := NewAuthManager("other", time.Hour)
	if err != nil {
		t.Fatalf("NewAuthManager() error = %v", err)
	}

	token, err := issuer.Issue(1, 2)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := verifier.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}
