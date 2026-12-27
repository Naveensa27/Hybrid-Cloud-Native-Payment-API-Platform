package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Payment API Platform is running and features are comming soon!")
		fmt.Fprintln(w, "Team Admin")
	})

	http.HandleFunc("/payment", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Payment API v1: Transaction Processed Successfully")
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ready")
	})

	fmt.Println("Starting Payment API on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}