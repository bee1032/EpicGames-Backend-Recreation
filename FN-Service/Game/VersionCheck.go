package game

import (
	"encoding/json"
	"net/http"
)

type VersionResponse struct {
	Type        string `json:"type"`
	AppRedirect string `json:"appRedirect,omitempty"`
}

type AuthToken struct {
	AccessToken string   `json:"access_token"`
	Scopes      []string `json:"scope"`
}

var CurrentVersion = "++Fortnite+Release-Live-CL-3471515-Windows"

func HasScope(token AuthToken, required string) bool {
	for _, scope := range token.Scopes {
		if scope == required {
			return true
		}
	}

	return false
}

func RegisterVersionCheck() {
	http.HandleFunc("GET /fortnite/api/versioncheck", versioncheck)
	http.HandleFunc("GET /fortnite/api/v2/versioncheck/{platform}", versioncheck)
}

func versioncheck(w http.ResponseWriter, r *http.Request) {
	version := r.URL.Query().Get("version")

	response := VersionResponse{
		Type: "NO_UPDATE",
	}

	if version != CurrentVersion {
		response.Type = "HARD_UPDATE"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
