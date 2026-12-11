package main

import (
	"fmt"
	AccountService "fun2/AccountService/Authentication"
	"fun2/AffiliateService"
	discovery "fun2/FN-Discovery-Search-Service"
	game "fun2/FN-Service/Game"
	creative "fun2/FN-Service/Game/Creative"
	privacysettings "fun2/FN-Service/Game/PrivacySettings"
	FriendsService "fun2/FriendsService/Old/Blocklist"
	service "fun2/LightswitchService/Service"
	"fun2/Random"
	WexService "fun2/WexService/Game"
	catalog "fun2/WexService/Game/Catalog"
	"net/http"
)

func main() {

	// This is so improper and I hate my life for it - bee 10:11 PM 12/9/2026
	http.HandleFunc("GET /waitingroom/api/waitingroom", Waitingroom)

	Random.Connect()

	// Idk if this a good way to handle it but wtf. - bee 8:52 PM 12/9/2026

	// Lightswitch Service - bee 2:02 AM 12/10/26
	service.RegisterService()
	service.RegisterStatus()

	// FN-Service - bee 2:00 AM 12/10/26
	game.RegisterVersionCheck()
	game.RegisterBRInventory()
	game.RegisterEnabledFeatures()
	game.RegisterEntitlementCheck()
	game.RegisterEntitlementRequestAccess()
	game.RegisterClientFeatureKeys()

	// FN-Service/Game/Creative - bee 2:01 AM 12/10/26
	creative.RegisterDiscoveryAccessToken()
	creative.RegisterIslandAccolades()

	// FN-Service/Game/PrivacySettings
	privacysettings.RegisterPrivacySettings()

	// Discovery Service - bee 2:00 AM 12/10/26
	discovery.RegisterSearchCreators()

	// Affiliate Service - bee 2:00 AM 12/10/26
	AffiliateService.RegisterSearchBySlug()
	AffiliateService.RegisterAffiliateService()

	// Friends Service - bee 2:00 AM 12/10/26
	FriendsService.RegisterBlock()

	// Account Service - bee 2:00 AM 12/10/26
	AccountService.RegisterToken()

	// Wex Service - bee 1:58 AM 12/10/26
	WexService.RegisterVersionCheck()
	WexService.RegisterVersionProbe()
	WexService.RegisterEntitlementCheck()
	WexService.RegisterEnabledFeatures()
	// This is still Wex Service but its in the catalog folder inside of the wex service folder - bee 2:08 AM 12/10/26
	catalog.RegisterKeychain()

	fmt.Println("Hosting on localhost:3551")

	http.ListenAndServe(":3551", nil)
}

// I hate this but its ok - bee 2:02 AM 12/10/26
func Waitingroom(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
