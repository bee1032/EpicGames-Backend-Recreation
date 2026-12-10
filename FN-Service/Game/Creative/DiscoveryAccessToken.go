package creative

import (
	"encoding/json"
	"net/http"
)

type DiscoveryAccessToken struct {
	BranchName string `json:"branchName"`
	AppId      string `json:"appId"`
	Token      string `json:"token"`
}

var Discovery DiscoveryAccessToken

func RegisterDiscoveryAccessToken() {
	http.HandleFunc("GET /fortnite/api/discovery/accessToken/{branch}", accessToken)
}

func accessToken(w http.ResponseWriter, r *http.Request) {
	branch := r.PathValue("branch")

	if branch == "" {
		http.Error(w, "Missing Branch", http.StatusBadRequest)
		return
	}

	Discovery := DiscoveryAccessToken{
		BranchName: branch,
		AppId:      "Fortnite",
		Token:      "w/l9eqaKGEi+qjDD4ldHIStcGZWeupBVFRKopauxGUk=",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Discovery)
}
