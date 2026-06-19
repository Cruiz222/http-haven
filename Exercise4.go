package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func Calculate(w http.ResponseWriter, r *http.Request) {
	op := r.URL.Query().Get("op")
	a := r.URL.Query().Get("a")
	b := r.URL.Query().Get("b")

	A, err := strconv.Atoi(a)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	B, err := strconv.Atoi(b)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
	}

	switch op {
	case "add":
		fmt.Fprintln(w, A+B)

	case "subtract":
		fmt.Fprintln(w, A-B)

	case "multiply":
		fmt.Fprintln(w, A*B)

	default:
		w.WriteHeader(http.StatusBadRequest)
	}

}
