package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Server is healthy")
	})

	http.HandleFunc("/crawl", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Crawl started")
		resp, _ := Fetch("https://cashfree.com")
		fmt.Fprintln(w, string(resp))
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func Fetch(url string) (body []byte, err error) {
	req, _ := http.NewRequest("GET", url, nil)
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, _ := client.Do(req)
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
