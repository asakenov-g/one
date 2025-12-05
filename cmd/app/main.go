package main

import (
	"fmt"
	"net/http"

	_ "go.mongodb.org/mongo-driver/mongo" // импортируем для go.sum
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello FFFF")
	})
	fmt.Println("Listening on port 8080")
	http.ListenAndServe(":8080", nil)
}
