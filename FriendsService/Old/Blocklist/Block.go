package FriendsService

// This is not finished yet - bee 9:53 PM 12/9/2026

import (
	"net/http"
)

func RegisterBlock() {
	http.HandleFunc("POST /friends/api/public/blocklist/{accountId}/{userId}", SetBlocked)
	http.HandleFunc("DELETE /friends/api/public/blocklist/{accountId}", ClearBlocked)
	http.HandleFunc("GET /friends/api/public/blocklist/{accountId}", ListBlocked)
	http.HandleFunc("GET /friends/api/public/blocklist/{accountId}/{userId}", UnBlocked)

}

func SetBlocked(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is the player that is blocking someone
	userId := r.PathValue("userId")       // This is the player that is getting blocked

	_ = accountId
	_ = userId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

func ClearBlocked(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is the player that is clearing the block list

	_ = accountId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

// Can't really do without a data base sadly - bee 9:50 PM 12/9/2026
func ListBlocked(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is the player that is listing the block list ( from them )

	_ = accountId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

func UnBlocked(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is the player that is clearing the block list
	userid := r.PathValue("userid")       // This is the player that is getting unblocked

	_ = accountId
	_ = userid

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}
