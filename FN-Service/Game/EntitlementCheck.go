package game

import (
	"net/http"
)

func RegisterEntitlementCheck() {
	http.HandleFunc("GET /fortnite/api/entitlementCheck", EntitlementCheck)
}

func EntitlementCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
	w.Header().Set("Content-Type", "application/json")
}
