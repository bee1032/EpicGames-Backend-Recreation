package privacysettings

import (
	"net/http"
)

func RegisterPrivacySettings() {
	http.HandleFunc("GET /fortnite/api/game/v2/privacy/account/{accountId}", GetSettings)
	http.HandleFunc("POST /fortnite/api/game/v2/privacy/account/{accountId}", UpdateSettings)
}

func GetSettings(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
	w.Header().Set("Content-Type", "application/json")
}

func UpdateSettings(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
	w.Header().Set("Content-Type", "application/json")
}
