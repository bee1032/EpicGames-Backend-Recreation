package game

import (
	AccountService "fun2/AccountService/Authentication"
	epicerrors "fun2/errors"
	"net/http"
)

func RegisterClientFeatureKeys() {
	http.HandleFunc("GET /fortnite/api/game/v2/clientfeaturekeys/{accountId}", ClientFeatureKeys)
}

// There is no exmaple of how this function works so idk - bee 6:26 PM 12/10/26
func ClientFeatureKeys(w http.ResponseWriter, r *http.Request) {
	AccountService.NewPermissionBW("fortnite:profile", "", "commands", "UPDATE")
	epicerrors.SendError(w, 400, "errors.com.epicgames.fortnite.invalid_featurekey_request", "Account access tier does not include any client feature keys", []string{}, -1, "fortnite", "prod-live")
}
