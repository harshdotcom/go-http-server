package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome to the Home Page!")
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Guest"
	}

	fmt.Fprintf(w, "Hello, %s!", name)
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "This is a simple HTTP server built in Go.")
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the form
	r.ParseForm()

	name := r.FormValue("name")
	message := r.FormValue("message")

	if name == "" || message == "" {
		http.Error(w, "Missing name or message", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Received message from %s: %s\n", name, message)
}

func main() {
	fmt.Println("Starting HTTP Server on port 8080 ...")

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/submit", submitHandler)

	http.ListenAndServe(":8080", nil)
}
