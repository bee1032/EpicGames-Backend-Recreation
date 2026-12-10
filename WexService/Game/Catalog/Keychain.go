package catalog

import (
	"encoding/json"
	"net/http"
)

func RegisterKeychain() {
	http.HandleFunc("GET /wex/api/game/v2/enabled_features", Keychain)
}

func Keychain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]any{})
}
