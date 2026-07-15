package jwt

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateAndParse(t *testing.T) {
	manager := NewManager("secret", time.Hour)
	userID := uuid.New()
	token, err := manager.Generate(userID, "organizer")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != userID || claims.Role != "organizer" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseRejectsExpiredAndNonHS256Tokens(t *testing.T) {
	manager := NewManager("secret", -time.Second)
	expired, err := manager.Generate(uuid.New(), "participant")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := manager.Parse(expired); err == nil {
		t.Fatal("Parse() accepted expired token")
	}

	claims := Claims{UserID: uuid.New(), Role: "organizer"}
	token := gojwt.NewWithClaims(gojwt.SigningMethodHS384, claims)
	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign HS384 token: %v", err)
	}
	if _, err := NewManager("secret", time.Hour).Parse(signed); err == nil {
		t.Fatal("Parse() accepted non-HS256 token")
	}
}
