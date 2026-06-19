package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/ping", Pong)
	http.HandleFunc("/hello", Query)
	http.HandleFunc("/count", Method)
	http.HandleFunc("/calculate", Calculate)
	http.HandleFunc("/agent", Agent)
	http.HandleFunc("/dashboard", Security)
	http.HandleFunc("/legacy", home)
	http.HandleFunc("/v2", Welcome)

	fmt.Println("server started on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
