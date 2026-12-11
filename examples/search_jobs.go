// Prints title, company and job page of the newest remote Python jobs.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type response struct {
	Jobs []struct {
		Title       string `json:"title"`
		CompanyName string `json:"company_name"`
		URL         string `json:"url"`
	} `json:"jobs"`
}

func main() {
	q := url.Values{"query": {"python"}, "page": {"0"}}
	res, err := http.Get("https://remotefirstjobs.com/api/search-jobs?" + q.Encode())
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		log.Fatalf("HTTP %d", res.StatusCode)
	}

	var data response
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		log.Fatal(err)
	}
	for _, job := range data.Jobs {
		fmt.Printf("%s | %s | %s\n", job.Title, job.CompanyName, job.URL)
	}
}
