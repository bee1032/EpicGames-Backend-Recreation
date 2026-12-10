package game

import (
	epicerrors "fun2/errors"
	"net/http"
	"slices"
)

var entitledAccounts []string // i dont think accounts exist yet so im using this to "store" accounts that have entitlement

func RegisterEntitlementRequestAccess() {
	http.HandleFunc("POST /fortnite/api/storeaccess/v1/request_access/{accountId}", EntitlementRequestAccess)
}

func EntitlementRequestAccess(w http.ResponseWriter, r *http.Request) {
	accountId := r.PathValue("accountId")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if isAccountEntitled(accountId) {
		epicerrors.SendError(w, 400, "errors.com.epicgames.bad_request", "Client requested access grant but already has the requested access entitlement", []string{}, 1001, "fortnite", "prod-live")
	} else {
		entitledAccounts = append(entitledAccounts, accountId)
		w.WriteHeader(http.StatusNoContent)
	}
}

func isAccountEntitled(s string) bool {
	return slices.Contains(entitledAccounts, s)
}
