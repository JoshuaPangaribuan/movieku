package jwt

import (
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
)

const allowedClockSkew = 30 * time.Second

var (
	acceptedAlgorithms = []jose.SignatureAlgorithm{jose.ES384}
	errMissingExpiry   = errors.New("token has no expiry")
)

type Config struct {
	Issuer              string
	Audience            string
	KeysFile            string
	KeysRefreshInterval time.Duration
}

type Verifier struct {
	issuer   string
	audience string
	keys     *keyFile
}

func NewVerifier(config Config) (*Verifier, error) {
	keys, err := openKeyFile(config.KeysFile, config.KeysRefreshInterval)
	if err != nil {
		return nil, err
	}
	return &Verifier{issuer: config.Issuer, audience: config.Audience, keys: keys}, nil
}

func (v *Verifier) Verify(raw string) (uuid.UUID, error) {
	token, err := josejwt.ParseSigned(raw, acceptedAlgorithms)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("parse token: %w", err)
	}
	var claims josejwt.Claims
	if err := token.Claims(v.keys.current(), &claims); err != nil {
		return uuid.UUID{}, fmt.Errorf("verify token signature: %w", err)
	}
	if claims.Expiry == nil {
		return uuid.UUID{}, errMissingExpiry
	}
	expected := josejwt.Expected{Issuer: v.issuer, AnyAudience: josejwt.Audience{v.audience}, Time: time.Now()}
	if err := claims.ValidateWithLeeway(expected, allowedClockSkew); err != nil {
		return uuid.UUID{}, fmt.Errorf("validate token claims: %w", err)
	}
	subject, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("token subject: %w", err)
	}
	return subject, nil
}
