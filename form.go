package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.ServeFile(w, r, "form.html")
			return
		}
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form data", http.StatusBadRequest)
			return
		}

		name := r.Form.Get("name")
		email := r.Form.Get("email")
		msg := r.Form.Get("message")

		fmt.Printf("Name: %s\n", name)
		fmt.Printf("Email: %s\n", email)
		fmt.Printf("Message: %s\n", msg)
		fmt.Fprintf(w, "Received form data:\n Name:%s\nEmail:%s\nMessage:%s", name, email, msg)
	})
	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
