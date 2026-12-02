package auth

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
)

var authDomain = os.Getenv("AUTH_DOMAIN")
var clientID = os.Getenv("CLIENT_ID")
var clientSecret = os.Getenv("CLIENT_SECRET")
var serverDomain = os.Getenv("SERVER_DOMAIN")

func Login(w http.ResponseWriter, r *http.Request) {
	sendToAuth(w, r)
}

func sendToAuth(w http.ResponseWriter, r *http.Request) {
	params := url.Values{}
	params.Add("client_id", clientID)
	params.Add("redirect_uri", fmt.Sprintf("%s/api/auth", serverDomain))
	params.Add("response_type", "code")
	params.Add("scope", "name slack_id")
	authURL := fmt.Sprintf("%s/oauth/authorize?%s", authDomain, params.Encode())

	http.Redirect(w, r, authURL, http.StatusSeeOther)
}
