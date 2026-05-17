package main

import (
	"log"
	"net/http"

	"github.com/nchernov/highload/internal/api"
)

func main() {
	router := api.NewRouter()

	log.Println("server listening on :8080")
	log.Println("pprof available at http://localhost:8080/debug/pprof/")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
