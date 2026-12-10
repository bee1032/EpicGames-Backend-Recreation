package WexService

import (
	"encoding/json"
	"net/http"
)

func RegisterEnabledFeatures() {
	http.HandleFunc("GET /wex/api/game/v2/enabled_features", EnabledFeatures)
}

func EnabledFeatures(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]any{})
}
