package AffiliateService

import (
	"encoding/json"
	"fmt"
	epicerrors "fun2/errors"
	"net/http"
)

type AffiliateSearchResponse struct {
	Elements []ActiveSlugCodes `json:"elements"`
	Paging   AffiliatePaging   `json:"paging"`
}

type AffiliatePaging struct {
	Count int `json:"count"`
	Start int `json:"start"`
	Total int `json:"total"`
}

func RegisterSearchBySlug() {
	http.HandleFunc("GET /affiliate/api/public/affiliates/search", SearchBySlug)
}

func SearchBySlug(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	slugSearchTerm := query.Get("slugSearchTerm")

	if slugSearchTerm == "" || len([]rune(slugSearchTerm)) < 3 {
		epicerrors.SendError(w, 404, "errors.com.epicgames.ecommerce.affiliate.invalid_slug_search_term", fmt.Sprintf("slugSearchTerm [n1] has to be at least three letters"), []string{"ni"}, 47033, "com.epicgames.ecp", "prod")
	}

	if slugSearchTerm == ActiveSlugCodesPlaceHolder.Slug {
		response := AffiliateSearchResponse{
			Elements: []ActiveSlugCodes{ActiveSlugCodesPlaceHolder},
			Paging: AffiliatePaging{
				Count: 0,
				Start: 0,
				Total: 0,
			},
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(response)
	}
}
