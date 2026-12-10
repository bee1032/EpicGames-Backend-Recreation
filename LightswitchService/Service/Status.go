package service

import (
	"encoding/json"
	"net/http"
)

func RegisterStatus() {
	http.HandleFunc("GET /lightswitch/api/service/{serviceId}/status", Status)
}

func Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	serviceID := r.PathValue("serviceId")

	for _, service := range services {
		if service.ServiceInstanceID == serviceID {
			json.NewEncoder(w).Encode(service)
			return
		}
	}

	http.Error(w, `{"error":"Service not found"}`, http.StatusNotFound)
}
