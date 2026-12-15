package nelly

import (
	"encoding/json"
	"net/http"
)

type NellyReport struct {
	Source                 string                 `json:"source"`
	EncounteredReportError bool                   `json:"encountered_report_error"`
	Results                map[string]NellyResult `json:"results"`
	Provider               string                 `json:"provider"`
}

type NellyResult struct {
	Provider    string           `json:"provider"`
	Successful  bool             `json:"successful"`
	Performance NellyPerformance `json:"performance"`
}

type NellyPerformance struct {
	E2E int64 `json:"e2e"`
}

func RegisterReport() {
	http.HandleFunc("POST /v1/report", Report)
}

func Report(w http.ResponseWriter, r *http.Request) {
	var report NellyReport

	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
