package auth

import "testing"
import "time"
import "github.com/google/uuid"

func TestJWTAuth(t *testing.T) {
	newRandomID := uuid.New()
	madeUpSecret := "notreal123"
	

	tokenString, err := MakeJWT(newRandomID, madeUpSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	returnedID, err := ValidateJWT(tokenString, madeUpSecret)
	if err != nil {
		t.Fatal(err)
	}

	if returnedID != newRandomID {
		t.Errorf("Got %v, Expected %v", returnedID, newRandomID)
	}
}

func TestJWTExpired(t *testing.T) {
	newRandomID := uuid.New()
	madeUpSecret := "notarealsecret123"

	tokenString, err := MakeJWT(newRandomID, madeUpSecret, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateJWT(tokenString, madeUpSecret)
	if err == nil {
		t.Error("Expected expired token to get rejected")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	newRandomID := uuid.New()
	
	tokenString, err := MakeJWT(newRandomID, "correct-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateJWT(tokenString, "wrong-secret")
	if err == nil {
		t.Error("Expected wrong secret to be rejected")
	}
}