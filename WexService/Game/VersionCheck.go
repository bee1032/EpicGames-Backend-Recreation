package WexService

import (
	"encoding/json"
	"net/http"
)

type VersionResponse struct {
	Type        string `json:"type"`
	AppRedirect string `json:"appRedirect,omitempty"`
}

func RegisterVersionCheck() {
	http.HandleFunc("GET /wex/api/v2/versioncheck/{platform}", versioncheck)
}

var CurrentVersion = "test"

func versioncheck(w http.ResponseWriter, r *http.Request) {
	platform := r.PathValue("platform")
	version := r.URL.Query().Get("version")

	response := VersionResponse{
		Type: "NO_UPDATE",
	}

	if platform != "Windows" {
		response.Type = "HARD_UPDATE"
	}

	if version != CurrentVersion {
		response.Type = "HARD_UPDATE"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
