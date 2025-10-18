package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, Combo Corner!")
}
func main() {
	http.HandleFunc("/", helloHandler)
	fmt.Println("Server is start on port 8080...")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		panic(err)
	}
}
