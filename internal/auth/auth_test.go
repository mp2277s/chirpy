package auth

import "testing"
import "time"
import "github.com/google/uuid"
import "net/http"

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

func TestGetBearerTokenMissingHeader(t *testing.T) {
	_, err := GetBearerToken(http.Header{})
	if err == nil {
		t.Error("Expecting error for missing header")
	}
}

func TestGetBearerToken(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer testing123	")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatal(err)
	}
	//Using %q to wrap string in quotes to see extra spaces
	if token != "testing123" {
		t.Errorf("Got %q, Expected %q", token, "testing123")
	}
}

func TestGetBearerTokenIncorrectFormat(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic	testing123")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Error("Expected BEARER header")
	}
}