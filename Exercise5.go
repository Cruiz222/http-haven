package main

import (
	"fmt"
	"net/http"
)

func Agent(w http.ResponseWriter, r *http.Request) {
	agent := r.Header.Get("User-Agent")

	if agent == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	fmt.Fprintln(w, "you are visitng us using:", agent)
}
