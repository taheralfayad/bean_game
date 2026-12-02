package game

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIssueAndParse(t *testing.T) {
	tokens, err := NewTokens("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}

	token, err := tokens.Issue(7, 42)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims, err := tokens.Parse(token)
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
	tokens, err := NewTokens("secret", time.Nanosecond)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}

	token, err := tokens.Issue(1, 2)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := tokens.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}

func TestMiddlewareExtractsClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tokens, err := NewTokens("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}
	auth := NewAuthenticator(tokens)

	token, err := tokens.Issue(7, 42)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	var gameId, playerId uint64

	router := gin.New()
	router.GET("/protected", auth.Middleware(), func(c *gin.Context) {
		claims, ok := auth.ClaimsFrom(c)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		gameId = claims.GameId
		playerId, _ = claims.PlayerId()
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gameId != 7 {
		t.Errorf("gameId = %d, want 7", gameId)
	}
	if playerId != 42 {
		t.Errorf("playerId = %d, want 42", playerId)
	}
}

func TestMiddlewareRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tokens, err := NewTokens("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}
	auth := NewAuthenticator(tokens)

	router := gin.New()
	router.GET("/protected", auth.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestParseWrongSecret(t *testing.T) {
	issuer, err := NewTokens("secret", time.Hour)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}
	verifier, err := NewTokens("other", time.Hour)
	if err != nil {
		t.Fatalf("NewTokens() error = %v", err)
	}

	token, err := issuer.Issue(1, 2)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := verifier.Parse(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}
