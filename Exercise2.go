package main

import (
	"fmt"
	"net/http"
)

func Query(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")

	if name == "" {
		fmt.Fprintln(w, "Hello, Guest!")
		return
	}

	fmt.Fprintf(w, "Hello, %s!", name)
}
