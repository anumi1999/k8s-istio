package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	cluster := os.Getenv("CLUSTER_NAME")
	service := "app-a"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from %s in %s!\n", service, cluster)
	})
	http.HandleFunc("/ping-app-b", func(w http.ResponseWriter, r *http.Request) {
		resp, err := http.Get("http://app-b.default.svc.cluster.local:8080/")
		if err != nil {
			http.Error(w, "Error calling app-b: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		fmt.Fprintf(w, "app-a in %s received -> ", cluster)
		resp.Write(w)
	})

	log.Printf("%s listening on :8080", service)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
