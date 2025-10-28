package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	cluster := os.Getenv("CLUSTER_NAME")
	service := "app-b"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Response from %s in %s\n", service, cluster)
	})

	log.Printf("%s listening on :8080", service)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
