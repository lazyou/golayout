package jwt

import (
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
)

type JWT struct {
	secretKey   string
	expiresTime int64
	Issuer      string
	Subject     string
}

type Token struct {
	Token     string
	ExpiresAt int64
}

func New(secretKey, Issuer, Subject string, expiresTime int64) *JWT {
	return &JWT{secretKey, expiresTime, Issuer, Subject}
}

// GenerateToken generate tokens used for auth
func (s *JWT) GenerateToken(audience, id string) (*Token, error) {
	now := time.Now().Unix()
	expiresAt := now + s.expiresTime

	claims := jwt.StandardClaims{
		Audience:  audience,  // 受众
		ExpiresAt: expiresAt, // 失效时间
		Id:        id,        // 编号
		IssuedAt:  now,       // 签发时间
		Issuer:    s.Issuer,  // 签发人
		NotBefore: now,       // 生效时间
		Subject:   s.Subject, // 主题
	}

	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString([]byte(s.secretKey))
	if err != nil {
		return nil, err
	}

	return &Token{
		Token:     token,
		ExpiresAt: expiresAt,
	}, err
}

// ParseToken parsing token
func (s *JWT) ParseToken(token string) (*jwt.StandardClaims, error) {
	token = strings.Replace(token, "Bearer ", "", 1)
	jwtToken, err := jwt.ParseWithClaims(token, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte([]byte(s.secretKey)), nil
	})

	if err == nil && jwtToken != nil {
		if claims, ok := jwtToken.Claims.(*jwt.StandardClaims); ok && jwtToken.Valid {
			return claims, nil
		}
	}

	return nil, err
}
