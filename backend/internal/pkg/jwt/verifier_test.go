package jwt_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/jwt"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

const (
	issuer   = "http://localhost:4433/"
	audience = "movieku"
	userID   = "0198c0de-0000-7000-8000-000000000001"
)

type VerifierSuite struct {
	suite.Suite
}

func TestVerifierSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(VerifierSuite))
}

func (s *VerifierSuite) TestVerify() {
	type testCase struct {
		change    func(*josejwt.Claims)
		signWith  func(trusted jose.JSONWebKey) jose.SigningKey
		wantError bool
	}
	now := time.Now()
	stranger := newKey(s.T(), "current")

	testcase.RunParallel(s.T(), map[string]testCase{
		"accepts a valid token": {},
		"rejects an expired token": {
			change:    func(c *josejwt.Claims) { c.Expiry = josejwt.NewNumericDate(now.Add(-time.Minute)) },
			wantError: true,
		},
		"rejects a token without an expiry": {
			change: func(c *josejwt.Claims) { c.Expiry = nil }, wantError: true,
		},
		"rejects a token that is not valid yet": {
			change:    func(c *josejwt.Claims) { c.NotBefore = josejwt.NewNumericDate(now.Add(time.Minute)) },
			wantError: true,
		},
		"rejects another issuer": {
			change: func(c *josejwt.Claims) { c.Issuer = "http://evil.example/" }, wantError: true,
		},
		"rejects another audience": {
			change: func(c *josejwt.Claims) { c.Audience = josejwt.Audience{"other"} }, wantError: true,
		},
		"rejects a missing audience": {
			change: func(c *josejwt.Claims) { c.Audience = nil }, wantError: true,
		},
		"rejects a subject that is not a UUID": {
			change: func(c *josejwt.Claims) { c.Subject = "ann" }, wantError: true,
		},
		"rejects a forged signature with a trusted key id": {
			signWith: func(jose.JSONWebKey) jose.SigningKey {
				return jose.SigningKey{Algorithm: jose.ES384, Key: stranger}
			},
			wantError: true,
		},
		"rejects a shared-secret signature": {
			signWith: func(jose.JSONWebKey) jose.SigningKey {
				return jose.SigningKey{Algorithm: jose.HS256, Key: jose.JSONWebKey{Key: make([]byte, 32), KeyID: "current"}}
			},
			wantError: true,
		},
	}, func(t *testing.T, test testCase) {
		trusted := newKey(t, "current")
		claims := validClaims(now)
		if test.change != nil {
			test.change(&claims)
		}
		signingKey := jose.SigningKey{Algorithm: jose.ES384, Key: trusted}
		if test.signWith != nil {
			signingKey = test.signWith(trusted)
		}

		got, err := newVerifier(t, writeKeys(t, trusted.Public())).Verify(sign(t, signingKey, claims))

		if test.wantError {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		assert.Equal(t, userID, got.String())
	})
}

func (s *VerifierSuite) TestRejectsMalformedToken() {
	trusted := newKey(s.T(), "current")

	_, err := newVerifier(s.T(), writeKeys(s.T(), trusted.Public())).Verify("not-a-token")

	s.Error(err)
}

func (s *VerifierSuite) TestKeyRotation() {
	synctest.Test(s.T(), func(t *testing.T) {
		previous, next := newKey(t, "previous"), newKey(t, "next")
		path := writeKeys(t, previous.Public())
		verifier := newVerifier(t, path)
		verify := func(key jose.JSONWebKey) error {
			_, err := verifier.Verify(sign(t, jose.SigningKey{Algorithm: jose.ES384, Key: key}, validClaims(time.Now())))
			return err
		}
		require.NoError(t, verify(previous))
		require.Error(t, verify(next))

		replaceKeys(t, path, previous.Public(), next.Public())
		time.Sleep(time.Minute)
		require.NoError(t, verify(previous))
		require.NoError(t, verify(next))

		require.NoError(t, os.WriteFile(path, []byte(`{"keys":`), 0o600))
		time.Sleep(time.Minute)
		require.NoError(t, verify(next), "keeps the previous keys while the file is unreadable")

		replaceKeys(t, path, next.Public())
		time.Sleep(time.Minute)
		require.Error(t, verify(previous))
		require.NoError(t, verify(next))
	})
}

func (s *VerifierSuite) TestNewVerifierRejectsUnusableKeys() {
	type testCase struct {
		path func(t *testing.T) string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"missing file": {path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing.json") }},
		"private key":  {path: func(t *testing.T) string { return writeKeys(t, newKey(t, "private")) }},
	}, func(t *testing.T, test testCase) {
		_, err := jwt.NewVerifier(configFor(test.path(t)))

		assert.Error(t, err)
	})
}

func configFor(path string) jwt.Config {
	return jwt.Config{Issuer: issuer, Audience: audience, KeysFile: path, KeysRefreshInterval: time.Minute}
}

func newVerifier(t *testing.T, path string) *jwt.Verifier {
	t.Helper()
	verifier, err := jwt.NewVerifier(configFor(path))
	require.NoError(t, err)
	return verifier
}

func newKey(t *testing.T, id string) jose.JSONWebKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	return jose.JSONWebKey{Key: key, KeyID: id, Algorithm: string(jose.ES384), Use: "sig"}
}

func writeKeys(t *testing.T, keys ...jose.JSONWebKey) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "keys.json")
	replaceKeys(t, path, keys...)
	return path
}

func replaceKeys(t *testing.T, path string, keys ...jose.JSONWebKey) {
	t.Helper()
	content, err := json.Marshal(jose.JSONWebKeySet{Keys: keys})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, content, 0o600))
}

func validClaims(now time.Time) josejwt.Claims {
	return josejwt.Claims{
		Issuer: issuer, Audience: josejwt.Audience{audience}, Subject: uuid.MustParse(userID).String(),
		IssuedAt: josejwt.NewNumericDate(now), NotBefore: josejwt.NewNumericDate(now),
		Expiry: josejwt.NewNumericDate(now.Add(10 * time.Minute)),
	}
}

func sign(t *testing.T, key jose.SigningKey, claims josejwt.Claims) string {
	t.Helper()
	signer, err := jose.NewSigner(key, (&jose.SignerOptions{}).WithType("JWT"))
	require.NoError(t, err)
	token, err := josejwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(t, err)
	return token
}
