package NellyService

import "net/http"

func RegisterReport() {
	http.HandleFunc("POST /v1/report", Report)
}

// TO lazy to finish it - bee 11:25 PM 12/9/26
func Report(w http.ResponseWriter, r *http.Request) {

}
