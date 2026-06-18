package auth

import "testing"

func TestGenerateAndParseToken(t *testing.T) {
	secret := "test-secret"
	token, err := GenerateToken(secret, "admin")
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if claims.Subject != "admin" {
		t.Fatalf("subject = %q, esperado %q", claims.Subject, "admin")
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	token, _ := GenerateToken("secret-a", "admin")
	if _, err := ParseToken("secret-b", token); err == nil {
		t.Fatal("ParseToken() debería fallar con un secreto distinto")
	}
}

func TestParseTokenGarbage(t *testing.T) {
	if _, err := ParseToken("secret", "no-es-un-jwt"); err == nil {
		t.Fatal("ParseToken() debería fallar con un token malformado")
	}
}
