package users_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/httprouter"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/jwt"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	kratosPublicURL = "http://localhost:4433"
	kratosAdminURL  = "http://localhost:4434"
	password        = "vK9#mazurka-Tulip7"
)

func TestAccountLifecycleAgainstKratos(t *testing.T) {
	keysFile := os.Getenv("TEST_VERIFICATION_KEYS")
	if keysFile == "" {
		t.Skip("TEST_VERIFICATION_KEYS is not set")
	}
	server := newServer(t, keysFile)
	email := uuid.New().String() + "@example.com"
	registration := map[string]string{
		"email": email, "password": password, "first_name": "Ann", "last_name": "Lee", "birth_date": "1990-01-31",
	}

	status, created := call(t, server, http.MethodPost, "/api/v1/users", "", registration)
	require.Equal(t, http.StatusCreated, status, created)
	t.Cleanup(func() { deleteIdentity(t, created["id"].(string)) })

	status, duplicate := call(t, server, http.MethodPost, "/api/v1/users", "", registration)
	assert.Equal(t, http.StatusConflict, status)
	assert.Equal(t, "USER_EMAIL_ALREADY_REGISTERED", duplicate["code"])

	registration["email"], registration["password"] = uuid.New().String()+"@example.com", "password123"
	status, weak := call(t, server, http.MethodPost, "/api/v1/users", "", registration)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, "USER_PASSWORD_REJECTED", weak["code"])

	credentials := map[string]string{"email": email, "password": "wrong password"}
	status, refused := call(t, server, http.MethodPost, "/api/v1/auth/login", "", credentials)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Equal(t, "USER_INVALID_CREDENTIALS", refused["code"])

	credentials["password"] = password
	status, session := call(t, server, http.MethodPost, "/api/v1/auth/login", "", credentials)
	require.Equal(t, http.StatusOK, status, session)
	refreshToken := map[string]any{"refresh_token": session["refresh_token"]}
	status, refreshed := call(t, server, http.MethodPost, "/api/v1/auth/refresh", "", refreshToken)
	require.Equal(t, http.StatusOK, status, refreshed)
	token := refreshed["access_token"].(string)
	status, profile := call(t, server, http.MethodGet, "/api/v1/users/me", token, nil)
	require.Equal(t, http.StatusOK, status, profile)
	assert.Equal(t, created["id"], profile["id"])
	assert.Equal(t, email, profile["email"])
	assert.Equal(t, "1990-01-31", profile["birth_date"])
	assert.Nil(t, profile["phone_number"])

	header, rest, _ := strings.Cut(token, ".")
	claims, signature, _ := strings.Cut(rest, ".")
	forged := header + "." + claims + "." + strings.Repeat("A", len(signature))
	status, _ = call(t, server, http.MethodGet, "/api/v1/users/me", forged, nil)
	assert.Equal(t, http.StatusUnauthorized, status)

	status, _ = call(t, server, http.MethodPost, "/api/v1/auth/logout", "", refreshToken)
	assert.Equal(t, http.StatusNoContent, status)
	status, ended := call(t, server, http.MethodPost, "/api/v1/auth/refresh", "", refreshToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Equal(t, "USER_SESSION_ENDED", ended["code"])
}

func newServer(t *testing.T, keysFile string) http.Handler {
	t.Helper()
	tokens, err := jwt.NewVerifier(jwt.Config{
		Issuer: kratosPublicURL + "/", Audience: "movieku", KeysFile: keysFile, KeysRefreshInterval: time.Minute,
	})
	require.NoError(t, err)
	publicURL, err := url.Parse(kratosPublicURL)
	require.NoError(t, err)
	adminURL, err := url.Parse(kratosAdminURL)
	require.NoError(t, err)

	server := httprouter.New(httpserver.Config{}, middleware.Errors)
	users.New(users.Dependencies{
		IdentityClient:    &http.Client{Timeout: 10 * time.Second},
		IdentityPublicURL: publicURL,
		IdentityAdminURL:  adminURL,
		Authenticate:      middleware.Authenticate(tokens.Verify),
		Validator:         validator.New(),
	}).RegisterRoutes(server)
	return server
}

func call(t *testing.T, server http.Handler, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	content, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(method, path, bytes.NewReader(content))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	var decoded map[string]any
	if response.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &decoded))
	}
	return response.Code, decoded
}

func deleteIdentity(t *testing.T, id string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodDelete, kratosAdminURL+"/admin/identities/"+id, nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	assert.Equal(t, http.StatusNoContent, response.StatusCode)
}
