package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"codeberg.org/r3z4/ith/internal/db"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

type Identity struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	SlackID   string `json:"slack_id"`
}

type UserInfoResponse struct {
	Identity Identity `json:"identity"`
}

func Auth(w http.ResponseWriter, r *http.Request) {
	token, err := getToken(r)
	if err != nil {
		slog.Error("failed to retrieve token", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userInfo, err := getUserInfo(token.AccessToken)
	if err != nil {
		slog.Error("failed to fetch user info", "error", err)
		http.Error(w, "failed to fetch user info", http.StatusBadGateway)
		return
	}

	if err := storeInDB(r.Context(), userInfo, token); err != nil {
		slog.Error("failed to persist user in database", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "authorization successful",
	})
}

func storeInDB(ctx context.Context, user *UserInfoResponse, token *TokenResponse) error {
	fullName := strings.TrimSpace(fmt.Sprintf("%s %s", user.Identity.FirstName, user.Identity.LastName))
	var expiry *time.Time
	if token.ExpiresIn > 0 {
		exp := time.Now().UTC().Add(time.Duration(token.ExpiresIn) * time.Second)
		expiry = &exp
	}

	query := `
		INSERT INTO users (id, name, slack_id, is_admin, hca_token, hca_token_expiry)
		VALUES ($1, $2, $3, FALSE, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			slack_id = EXCLUDED.slack_id,
			hca_token = EXCLUDED.hca_token,
			hca_token_expiry = EXCLUDED.hca_token_expiry;
	`

	_, err := db.DB.ExecContext(
		ctx,
		query,
		user.Identity.ID,
		fullName,
		user.Identity.SlackID,
		token.AccessToken,
		expiry,
	)
	return err
}

func getToken(r *http.Request) (*TokenResponse, error) {
	code := r.URL.Query().Get("code")
	if code == "" {
		return nil, fmt.Errorf("missing code parameter")
	}

	formData := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"redirect_uri":  {fmt.Sprintf("%s/api/auth", serverDomain)},
		"code":          {code},
		"grant_type":    {"authorization_code"},
	}

	resp, err := http.PostForm(fmt.Sprintf("%s/oauth/token", authDomain), formData)
	if err != nil {
		return nil, fmt.Errorf("failed to make token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token request returned status %d: %s", resp.StatusCode, string(body))
	}

	var token TokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &token, nil
}

