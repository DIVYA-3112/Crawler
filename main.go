package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Server is healthy")
	})

	http.HandleFunc("/crawl", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Crawl started")
		resp, _ := Fetch("https://cashfree.com")
		fmt.Fprintln(w, resp)
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func Fetch(url string) (links []string, err error) {
	req, _ := http.NewRequest("GET", url, nil)
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, _ := client.Do(req)
	doc, _ := goquery.NewDocumentFromReader(resp.Body)
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exist := s.Attr("href")
		if exist {
			// validate before appending
			if ValidateLink(href) {
				links = append(links, href)
				fmt.Println(href)
			}
		}
	})

	defer resp.Body.Close()
	return links, nil
}

// rules to exclude the unnecessary links
func ValidateLink(url string) bool {
	// 1. remove if start wiht slash(/), hash(#)
	if url == "" || (url[0] == '/' || url[0] == '#') {
		return false
	}
	return true
}
