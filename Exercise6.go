package main

import (
	"fmt"
	"net/http"
)

func Security(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("X-Api-Key")

	if key != "secret123" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	fmt.Fprintln(w, "Welcome")
}
