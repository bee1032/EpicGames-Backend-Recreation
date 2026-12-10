package AffiliateService

import (
	"encoding/json"
	"fmt"
	epicerrors "fun2/errors"
	"net/http"
)

type ActiveSlugCodes struct {
	Id          string `json:"id"`
	Slug        string `json:"slug"`
	DisplayName string `json:"displayName"`
	Status      string `json:"status"`
	Verified    bool   `json:"verified"`
}

type Error404Code struct {
	ErrorCode          string   `json:"errorCode"`
	ErrorMessage       string   `json:"errorMessage"`
	MessageVars        []string `json:"messageVars"`
	NumericErrorCode   int      `json:"numericErrorCode"`
	OriginatingService string   `json:"originatingService"`
	Intent             string   `json:"intent"`
}

// temp placeholder just for now - bee 8:57 PM 12/9/2026
var ActiveSlugCodesPlaceHolder = ActiveSlugCodes{
	Id:          "4735ce9132924caf8a5b17789b40f79c",
	Slug:        "bee",
	DisplayName: "Bee",
	Status:      "ACTIVE",
	Verified:    true,
}

func RegisterAffiliateService() {
	http.HandleFunc("GET /affiliate/api/public/affiliates/slug/{slug}", GetSlug)
}

func GetSlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	if slug == ActiveSlugCodesPlaceHolder.Slug {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(ActiveSlugCodesPlaceHolder)
		return
	}

	epicerrors.SendError(w, 404, "errors.com.epicgames.ecommerce.affiliate.not_found", fmt.Sprintf("Sorry, the affiliate cannot be found by slug [%s].", slug), []string{}, 47010, "com.epicgames.ecp", "prod")
}
