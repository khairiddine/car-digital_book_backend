package utils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Récupérer la clé secrète depuis les variables d'environnement
var SECRET_KEY = []byte(os.Getenv("JWT_SECRET_KEY"))

type Claims struct {
	Email string             `json:"email"`
	ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	jwt.RegisteredClaims
}

// Vérifier si la clé secrète est définie
// Récupérer la clé secrète depuis les variables d'environnement
func getSecretKey() ([]byte, error) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		return nil, errors.New("JWT secret key is not set in the environment")
	}
	return []byte(secretKey), nil
}

// Générer un JWT
func GenerateJWT(email string, id primitive.ObjectID) (string, error) {
	secretKey, err := getSecretKey()
	if err != nil {
		return "", fmt.Errorf("failed to get secret key: %v", err)
	}

	// Définir les claims du JWT
	claims := Claims{
		Email: email,
		ID:    id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Expiration de 24h
		},
	}

	// Créer le token avec les claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Signer le token avec la clé secrète
	signedToken, err := token.SignedString(secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %v", err)
	}

	return signedToken, nil
}

// Valider un JWT
func ValidateToken(tokenString string) (*Claims, error) {
	secretKey, err := getSecretKey()
	if err != nil {
		return nil, err
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return secretKey, nil
	})

	if err != nil {
		fmt.Println("Token parsing error:", err)
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func ParseRSAPublicKey(n, e string) (*rsa.PublicKey, error) {
	// Décoder `n` (modulus) depuis Base64URL
	nBytes, err := base64.RawURLEncoding.DecodeString(n)
	if err != nil {
		return nil, errors.New("failed to decode modulus")
	}

	// Décoder `e` (exponent) depuis Base64URL
	eBytes, err := base64.RawURLEncoding.DecodeString(e)
	if err != nil {
		return nil, errors.New("failed to decode exponent")
	}

	// Convertir `e` en entier
	var exponent int
	if len(eBytes) == 3 { // Valeur typique pour Google (65537)
		exponent = int(eBytes[0])<<16 | int(eBytes[1])<<8 | int(eBytes[2])
	} else if len(eBytes) == 1 {
		exponent = int(eBytes[0])
	} else {
		return nil, errors.New("unexpected exponent length")
	}

	// Construire la clé publique RSA
	pubKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: exponent,
	}

	return pubKey, nil
}

func validatePublicKey(pub *rsa.PublicKey) error {
	derBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return errors.New("invalid RSA public key")
	}
	if len(derBytes) == 0 {
		return errors.New("empty RSA public key")
	}
	return nil
}
