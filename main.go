package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func handleWork(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	fmt.Fprintln(w, "Work completed")

	duration := time.Since(start)
	log.Printf("Handled %s in %s", r.URL.Path, duration)
}
func main() {
	http.HandleFunc("/work", handleWork)

	log.Println("Server running at http://localhost:8080/work")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
