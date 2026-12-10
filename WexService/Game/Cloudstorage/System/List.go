package system

import (
	AccountService "fun2/AccountService/Authentication"
	"net/http"
)

// Im coding in bed right now lol - bee 5:11 AM 12/10/26
func RegisterList() {
	http.HandleFunc("GET /wex/api/cloudstorage/system", List)
}

// Honestly Just getting these funcs places here as stubs because im in bed and dont want to do it - bee 5:12 AM 12/10/26
func List(w http.ResponseWriter, r *http.Request) {
	// Lowkey I got bored 😭 - bee 5:18 AM 12/10/26
	AccountService.NewPermissionDA("wexp:cloudstorage", "system", "READ")
}
