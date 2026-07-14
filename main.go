package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Newsletter is the core entity (build variant 5).
type Newsletter struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Notes string `json:"notes"`
}

var items = []Newsletter{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting newsletter service, pw=" + dbPassword)
	http.HandleFunc("/newsletters", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
