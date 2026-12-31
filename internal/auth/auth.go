package auth

import "github.com/alexedwards/argon2id"
import "github.com/golang-jwt/jwt/v5"
import "github.com/google/uuid"
import "time"
import "net/http"
import "errors"
import "strings"
import "crypto/rand"
import "encoding/hex"

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}

//Ch6-L4 Adding JWTs and Validating JWT

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:		"chirpy-access",
		IssuedAt:	jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt:	jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject:	userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		func(t *jwt.Token) (interface{}, error) {
			return []byte(tokenSecret), nil
		},
	)
	if err != nil {
		return uuid.Nil, err
	}

	userIDString, err := token.Claims.GetSubject()

	if err != nil {
		return uuid.Nil, err
	}
	
	return uuid.Parse(userIDString)
}

//Ch6-L5 - JWT Auth

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")

	if authHeader == "" {
		return "", errors.New("Missing Header")
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", errors.New("Wrong Header Format")
	}

	return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer ")), nil
}

//Ch6-L8 - Refresh Tokens
func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)
	return hex.EncodeToString(key)
}