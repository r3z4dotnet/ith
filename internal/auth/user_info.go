package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func getUserInfo(accessToken string) (*UserInfoResponse, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/me", authDomain), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create me request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute me request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read me response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("me endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var userInfo UserInfoResponse
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode me response: %w", err)
	}

	return &userInfo, nil
}
