package discovery

import (
	"encoding/json"
	AccountService "fun2/AccountService/Authentication"
	"net/http"
)

type SearchRequest struct {
	CreatorTerm string `json:"creatorTerm"`
}

func RegisterSearchCreators() {
	http.HandleFunc("POST /api/creator-search/v1/search", Search)
}

func Search(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("accountId")
	permission := AccountService.NewPermission("discovery:search", accountID, "READ")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permission)
}
