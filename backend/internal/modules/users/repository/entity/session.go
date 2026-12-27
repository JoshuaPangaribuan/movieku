package entity

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

const invalidCredentialsMessage = 4000006

var errUnusableAccessToken = errors.New("identity service returned an unusable access token")

type LoginFlow struct {
	ID string `json:"id"`
	UI struct {
		Messages []Message `json:"messages"`
	} `json:"ui"`
}

type LoginSubmission struct {
	Method     string `json:"method"`
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type LoginResult struct {
	SessionToken string `json:"session_token"`
}

type LogoutSubmission struct {
	SessionToken string `json:"session_token"`
}

type TokenizedSession struct {
	Tokenized string `json:"tokenized"`
}

func NewLoginSubmission(email domain.Email, password string) LoginSubmission {
	return LoginSubmission{Method: "password", Identifier: string(email), Password: password}
}

func (f LoginFlow) Rejection() error {
	ids := make([]int64, 0, len(f.UI.Messages))
	for _, message := range f.UI.Messages {
		if message.ID == invalidCredentialsMessage {
			return domain.ErrInvalidCredentials
		}
		ids = append(ids, message.ID)
	}
	return fmt.Errorf("identity service rejected the login: %v", ids)
}

func (s TokenizedSession) AccessToken() (domain.AccessToken, error) {
	parts := strings.Split(s.Tokenized, ".")
	if len(parts) != 3 {
		return domain.AccessToken{}, errUnusableAccessToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return domain.AccessToken{}, errUnusableAccessToken
	}
	var claims struct {
		ExpiresAt int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.ExpiresAt == 0 {
		return domain.AccessToken{}, errUnusableAccessToken
	}
	return domain.AccessToken{Value: s.Tokenized, ExpiresAt: time.Unix(claims.ExpiresAt, 0).UTC()}, nil
}
