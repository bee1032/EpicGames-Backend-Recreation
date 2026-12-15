package nelly

import (
	"encoding/json"
	"net/http"
)

type SubTask struct {
	TaskID   string `json:"task_id"`
	Provider string `json:"provider"`
	Endpoint string `json:"endpoint"`
}

type ReportTarget struct {
	TaskID   string `json:"task_id"`
	Provider string `json:"provider"`
	Endpoint string `json:"endpoint"`
}

type TaskResponse struct {
	SubTasks []SubTask      `json:"sub_tasks"`
	ReportTo []ReportTarget `json:"report_to"`
}

func RegisterTask() {
	http.HandleFunc("GET /v1/task", Task)
}

func Task(w http.ResponseWriter, r *http.Request) {
	response := TaskResponse{
		SubTasks: []SubTask{
			{
				TaskID:   "fastly_small_get",
				Provider: "fastly",
				Endpoint: "https://nelly-service-prod-fastly.ecosec.on.epicgames.com/v1/asset/fn_1k.jpeg",
			},
			{
				TaskID:   "cloudflare_small_get",
				Provider: "cloudflare",
				Endpoint: "https://nelly-service-prod-cloudflare.ecosec.on.epicgames.com/v1/asset/fn_1k.jpeg",
			},
			{
				TaskID:   "cloudfront_small_get",
				Provider: "cloudfront",
				Endpoint: "https://nelly-service-prod-cloudfront.ecosec.on.epicgames.com/v1/asset/fn_1k.jpeg",
			},
			{
				TaskID:   "direct_small_get",
				Provider: "direct",
				Endpoint: "https://nelly-service-prod.ecbc.live.use1a.on.epicgames.com/v1/asset/fn_1k.jpeg",
			},
			{
				TaskID:   "akamai_small_get",
				Provider: "akamai",
				Endpoint: "https://nelly-service-prod-akamai.ecosec.on.epicgames.com/v1/asset/fn_1k.jpeg",
			},
		},
		ReportTo: []ReportTarget{
			{
				TaskID:   "",
				Provider: "direct",
				Endpoint: "https://nelly-service-prod.ecbc.live.use1a.on.epicgames.com/v1/report",
			},
			{
				TaskID:   "",
				Provider: "fastly",
				Endpoint: "https://nelly-service-prod-fastly.ecosec.on.epicgames.com/v1/report",
			},
			{
				TaskID:   "",
				Provider: "cloudflare",
				Endpoint: "https://nelly-service-prod-cloudflare.ecosec.on.epicgames.com/v1/report",
			},
			{
				TaskID:   "",
				Provider: "akamai",
				Endpoint: "https://nelly-service-prod-akamai.ecosec.on.epicgames.com/v1/report",
			},
			{
				TaskID:   "",
				Provider: "cloudfront",
				Endpoint: "https://nelly-service-prod-cloudfront.ecosec.on.epicgames.com/v1/report",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
