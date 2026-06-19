package main

import (
	"fmt"
	"io"
	"net/http"
)

func Method(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		fmt.Fprintln(w, "Send a POST request with text to count words")

	case http.MethodPost:
		text, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprintln(w, len(string(text)))
	}
}
