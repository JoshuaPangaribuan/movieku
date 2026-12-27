package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

var errIdentityServiceUnavailable = apperror.Unavailable("IDENTITY_SERVICE_UNAVAILABLE", "accounts are temporarily unavailable")

func send(ctx context.Context, client *http.Client, method string, target *url.URL, sessionToken string, body any, resultByStatus map[int]any) (int, error) {
	request, err := newRequest(ctx, method, target, sessionToken, body)
	if err != nil {
		return 0, err
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, errIdentityServiceUnavailable.WithCause(err)
	}
	defer response.Body.Close()

	result, expected := resultByStatus[response.StatusCode]
	if !expected {
		return 0, unexpectedStatus(response.StatusCode)
	}
	if result != nil {
		if err := json.NewDecoder(response.Body).Decode(result); err != nil {
			return 0, errIdentityServiceUnavailable.WithCause(err)
		}
	}
	return response.StatusCode, nil
}

func newRequest(ctx context.Context, method string, target *url.URL, sessionToken string, body any) (*http.Request, error) {
	var content bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&content).Encode(body); err != nil {
			return nil, err
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, target.String(), &content)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if sessionToken != "" {
		request.Header.Set("Authorization", "Bearer "+sessionToken)
	}
	return request, nil
}

func unexpectedStatus(status int) error {
	err := fmt.Errorf("identity service answered with status %d", status)
	if status >= http.StatusInternalServerError || status == http.StatusTooManyRequests {
		return errIdentityServiceUnavailable.WithCause(err)
	}
	return err
}
