package AccountService

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fun2/Random"
	"log"
	"net/http"
	"time"
)

type TokenResponse struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int    `json:"expires_in"`
	ExpiresAt        string `json:"expires_at"`
	TokenType        string `json:"token_type"`
	RefreshToken     string `json:"refresh_token"`
	RefreshExpires   int    `json:"refresh_expires"`
	RefreshExpiresAt string `json:"refresh_expires_at"`
	AccountID        string `json:"account_id"`
	ClientID         string `json:"client_id"`
	InternalClient   bool   `json:"internal_client"`
	ClientService    string `json:"client_service"`
	DisplayName      string `json:"displayName"`
	App              string `json:"app"`
	InAppID          string `json:"in_app_id"`
	DeviceID         string `json:"device_id"`
}

func RegisterToken() {
	http.HandleFunc("POST /account/api/oauth/token", Token)
	http.HandleFunc("POST /account/api/oauth/verify", Verify)
	http.HandleFunc("DELETE /account/api/oauth/sessions/kill", KillSession)
	http.HandleFunc("DELETE /account/api/oauth/sessions/kill/{token}", KillSessionToken)
}

func SaveToken(response TokenResponse) error {
	_, err := Random.DB.Exec(`
        INSERT INTO tokens (
            access_token,
            expires_in,
            expires_at,
            token_type,
            refresh_token,
            refresh_expires,
            refresh_expires_at,
            account_id,
            client_id,
            internal_client,
            client_service,
            display_name,
            app,
            in_app_id,
            device_id
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `,
		response.AccessToken,
		response.ExpiresIn,
		response.ExpiresAt,
		response.TokenType,
		response.RefreshToken,
		response.RefreshExpires,
		response.RefreshExpiresAt,
		response.AccountID,
		response.ClientID,
		response.InternalClient,
		response.ClientService,
		response.DisplayName,
		response.App,
		response.InAppID,
		response.DeviceID,
	)

	return err
}

func GenerateToken() string {
	token := make([]byte, 32)

	_, err := rand.Read(token)
	if err != nil {
		panic(err)
	}

	return "eg1~" + hex.EncodeToString(token)
}

func Token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	accountID := r.FormValue("account_id")
	if accountID == "" {
		accountID = "fornite"
	}

	clientID := "fornite"
	displayName := "fornite"

	now := time.Now().UTC()

	expiresIn := 28800
	refreshExpires := 86400

	response := TokenResponse{
		AccessToken:      GenerateToken(),
		ExpiresIn:        expiresIn,
		ExpiresAt:        now.Add(time.Duration(expiresIn) * time.Second).Format(time.RFC3339Nano),
		TokenType:        "bearer",
		RefreshToken:     GenerateToken(),
		RefreshExpires:   refreshExpires,
		RefreshExpiresAt: now.Add(time.Duration(refreshExpires) * time.Second).Format(time.RFC3339Nano),
		AccountID:        accountID,
		ClientID:         clientID,
		InternalClient:   true,
		ClientService:    "fortnite",
		DisplayName:      displayName,
		App:              "fortnite",
		InAppID:          accountID,
		DeviceID:         "fortnite",
	}

	if err := SaveToken(response); err != nil {
		log.Println("Failed to save token:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func GetToken(accountID string) (string, error) {
	var accessToken string

	err := Random.DB.QueryRow(`
        SELECT access_token
        FROM tokens
        WHERE account_id = ?
        LIMIT 1
    `, accountID).Scan(&accessToken)

	if err != nil {
		return "", err
	}

	return accessToken, nil
}

func Verify(w http.ResponseWriter, r *http.Request) {
	accountID := "fornite"
	clientID := "fornite"
	displayName := "fornite"

	now := time.Now().UTC()

	expiresIn := 28800
	refreshExpires := 86400

	response := TokenResponse{
		AccessToken:      GenerateToken(),
		ExpiresIn:        expiresIn,
		ExpiresAt:        now.Add(time.Duration(expiresIn) * time.Second).Format(time.RFC3339Nano),
		TokenType:        "bearer",
		RefreshToken:     GenerateToken(),
		RefreshExpires:   refreshExpires,
		RefreshExpiresAt: now.Add(time.Duration(refreshExpires) * time.Second).Format(time.RFC3339Nano),
		AccountID:        accountID,
		ClientID:         clientID,
		InternalClient:   true,
		ClientService:    "fortnite",
		DisplayName:      displayName,
		App:              "fortnite",
		InAppID:          accountID,
		DeviceID:         "fortnite",
	}

	GetToken(accountID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func KillSession(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status": "OK",
		"code":   200,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func KillSessionToken(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status": "OK",
		"code":   200,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
