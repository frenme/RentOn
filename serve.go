package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "flats")
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
