package main

import (
	_ "embed"
	"fmt"
	"net/http"
)

//go:embed bg.jpg
var bgImage []byte

func main() {
	// Serve the embedded image
	http.HandleFunc("/bg.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg") // Change to "image/png" if using a .png file
		w.Write(bgImage)
	})

	// Serve the HTML page with the background image
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `<!DOCTYPE html>
<html>
<head>
	<title>Payment API Platform</title>
	<style>
		body {
			margin: 0;
			height: 100vh;
			display: flex;
			justify-content: center;
			align-items: center;
			font-family: Arial, sans-serif;
			color: white;
			background-image: url('/bg.jpg');
			background-size: cover;
			background-position: center;
		}
		.card {
			background: rgba(0, 0, 0, 0.6);
			padding: 40px;
			border-radius: 12px;
			text-align: center;
		}
	</style>
</head>
<body>
	<div class="card">
		<h1>Payment API Platform is running!</h1>
		<p>Features are coming soon.</p>
		<p><strong>— Team Admin</strong></p>
	</div>
</body>
</html>`
		fmt.Fprint(w, html)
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