package WexService

import (
	"net/http"
)

func RegisterVersionProbe() {
	http.HandleFunc("GET /wex/api/game/version-probe", VersionProbe)
}

// I dont know how this works but its ok - bee 1:56 AM 12/10/26
func VersionProbe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-EpicGames-WEX-BuildVersion", "1.88.244-r17036752")
	w.Header().Set("X-EpicGames-WEX-PlatformId", "WindowsNoEditor")
	w.Header().Set("X-EpicGames-WEX-PurchaseFlow", "EpicStore")

	w.Header().Set("Content-Type", "application/json")
}
