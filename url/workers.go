package url

import (
	"context"
	"net/http"
	"time"

	"github.com/guilherme-beckman/url-health-checker/checker"
)

// worker thhat receives strings
func UrlWorker(urls <-chan string, results chan<- checker.Result, client *http.Client) {
	timeoutTime := 5 * time.Millisecond
	for url := range urls {
		results <- checker.Check(context.Background(), url, timeoutTime, client)
	}
}
