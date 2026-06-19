package main

import (
	"fmt"
	"net/http"
)

func Pong(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}
