package game

import (
	"encoding/json"
	"net/http"
)

type Profile struct {
	Stash Stash `json:"stash"`
}

type Stash struct {
	GlobalCash int `json:"globalcash"`
}

func RegisterBRInventory() {
	http.HandleFunc("GET /fortnite/api/game/v2/br-inventory/account/{accountId}", Accountbr)
}

func Accountbr(w http.ResponseWriter, r *http.Request) {
	profile := Profile{
		Stash: Stash{
			GlobalCash: 612,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}
