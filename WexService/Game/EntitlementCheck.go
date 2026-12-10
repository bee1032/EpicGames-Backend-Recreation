package WexService

import "net/http"

func RegisterEntitlementCheck() {
	http.HandleFunc("GET /wex/api/entitlementCheck", VersionProbe)
}

func EntitlementCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
