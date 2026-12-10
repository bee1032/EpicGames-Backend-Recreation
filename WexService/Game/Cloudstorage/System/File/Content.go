package File

import "net/http"

func RegisterContent() {
	http.HandleFunc("GET /wex/api/cloudstorage/system/{uniqueFilename}", Content)
}

// Wont work for now because idk how to do this and how it actually works on server side - bee 5:07 AM 12/10/26
func Content(w http.ResponseWriter, r *http.Request) {

}
