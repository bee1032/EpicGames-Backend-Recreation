package service

import (
	"encoding/json"
	"net/http"
)

type LauncherInfoDTO struct {
	AppName       string `json:"appName"`
	CatalogItemID string `json:"catalogItemId"`
	Namespace     string `json:"namespace"`
}

type Service struct {
	ServiceInstanceID  string           `json:"serviceInstanceId"`
	Status             string           `json:"status"`
	Message            string           `json:"message"`
	MaintenanceUri     *string          `json:"maintenanceUri"`
	OverrideCatalogIds []string         `json:"overrideCatalogIds"`
	AllowedActions     []string         `json:"allowedActions"`
	Banned             bool             `json:"banned"`
	LauncherInfoDTO    *LauncherInfoDTO `json:"launcherInfoDTO"`
}

var services = []Service{
	{
		ServiceInstanceID: "kairos",
		Status:            "DOWN",
		Message:           "Farewell. Thank you for all the memories.",
		OverrideCatalogIds: []string{
			"a7f138b2e51945ffbfdacc1af0541053",
		},
		AllowedActions: []string{},
		Banned:         false,
	},
	{
		ServiceInstanceID: "fortnite",
		Status:            "UP",
		Message:           "Fortnite is online",
		OverrideCatalogIds: []string{
			"a7f138b2e51945ffbfdacc1af0541053",
		},
		AllowedActions: []string{},
		Banned:         false,
		LauncherInfoDTO: &LauncherInfoDTO{
			AppName:       "Fortnite",
			CatalogItemID: "4fe75bbc5a674f4f9b356b5c90567da5",
			Namespace:     "fn",
		},
	},
}

func RegisterService() {
	http.HandleFunc("GET /lightswitch/api/service/bulk/status", Vxcn)
}

func Vxcn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	serviceIDs := r.URL.Query()["serviceId"]

	if len(serviceIDs) == 0 {
		json.NewEncoder(w).Encode(services)
		return
	}

	var result []Service

	for _, id := range serviceIDs {
		for _, service := range services {
			if service.ServiceInstanceID == id {
				result = append(result, service)
			}
		}
	}

	json.NewEncoder(w).Encode(result)
}
