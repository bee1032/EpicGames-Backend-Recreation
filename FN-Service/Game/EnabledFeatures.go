package game

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Operations []string `json:"operations"`
}

func RegisterEnabledFeatures() {
	http.HandleFunc("GET /fortnite/api/game/v2/enabled_features", EnabledFeatures)
}

func EnabledFeatures(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Operations: []string{
			"store",
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
