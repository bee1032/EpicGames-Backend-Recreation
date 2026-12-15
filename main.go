package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Hosting on localhost:3551")

	http.ListenAndServe(":3551", nil)
}
