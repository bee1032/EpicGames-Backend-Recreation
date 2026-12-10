package creative

import (
	"encoding/json"
	"net/http"
)

func RegisterIslandAccolades() {
	http.HandleFunc("GET /fortnite/api/game/v2/accolades/{islandCode}/{islandVersion}", IslandAccolades)
}

// Its a server side endpoint there is no example response.
// https://github.com/LeleDerGrasshalmi/FortniteEndpointsDocumentation/blob/7c53cc79698d01ebcec328993a2cec6ca58158e2/EpicGames/FN-Service/Game/Creative/IslandAccolades.md
func IslandAccolades(w http.ResponseWriter, r *http.Request) {
	IslandCode := r.PathValue("islandCode")
	IslandVersion := r.PathValue("islandVersion")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(IslandVersion)
	json.NewEncoder(w).Encode(IslandCode)
}
