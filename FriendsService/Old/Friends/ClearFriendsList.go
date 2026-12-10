package FriendService

import "net/http"

func RegisterFriend() {
	http.HandleFunc("DELETE /friends/api/public/friends/{accountId}", ClearFriendsList)
	http.HandleFunc("GET /friends/api/public/friends/{accountId}", FriendsList)
	http.HandleFunc("POST /friends/api/public/friends/{accountId}/{friendId}", AddList)
	http.HandleFunc("DELETE /friends/api/public/friends/{accountId}/{friendId}", RemoveList)
}

func ClearFriendsList(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is just the player

	_ = accountId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

// Dont really want to do the stuff for it right now so it stays - bee 9:56 PM 12/9/2026
// https://github.com/LeleDerGrasshalmi/FortniteEndpointsDocumentation/blob/7c53cc79698d01ebcec328993a2cec6ca58158e2/EpicGames/FriendsService/Old/Friends/FriendsList.md
func FriendsList(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is just the player

	_ = accountId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

// Can't be asked to do this right now - bee 9:58 PM 12/9/2026
// Also I need to come back to this later and add parental controls pin so its proper :3 - bee 9:58 PM 12/9/2026
func AddList(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is just the player
	friendId := r.PathValue("friendId")   // This is just the player that is getting added

	_ = accountId
	_ = friendId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}

func RemoveList(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId") // This is just the player
	friendId := r.PathValue("friendId")   // This is just the player that is getting added

	_ = accountId
	_ = friendId

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNoContent)
}
