package auth

import "testing"

func TestPasswordAndTokenLifecycle(t *testing.T) {
	hash, err := HashPassword("s3curePass!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if !VerifyPassword(hash, "s3curePass!") {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("expected wrong password to fail")
	}

	a := NewAuth("access_secret_at_least_32_characters", "refresh_secret_at_least_32_characters")
	tok, exp, err := a.GenerateAuthToken("user-1", "ash", "player")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if exp.IsZero() || tok.AccessToken == "" || tok.RefreshToken == "" {
		t.Fatal("expected non-empty tokens and refresh expiry")
	}

	accessClaims, err := a.ValidateAccessToken(tok.AccessToken)
	if err != nil {
		t.Fatalf("validate access token: %v", err)
	}
	if accessClaims.UserId != "user-1" || accessClaims.TokenUse != TokenUseAccess {
		t.Fatalf("unexpected access claims: %+v", accessClaims)
	}

	// Refresh token must NOT be accepted as an access token.
	if _, err := a.ValidateAccessToken(tok.RefreshToken); err == nil {
		t.Fatal("refresh token must fail access token validation")
	}
	if _, err := a.ValidateRefreshToken(tok.RefreshToken); err != nil {
		t.Fatalf("validate refresh token: %v", err)
	}
}
