package url

import (
	"github.com/guilherme-beckman/url-health-checker/checker"
)

// worker thhat receives strings
func UrlWorker(urls <-chan string, results chan<- checker.Result) {
	for url := range urls {
		results <- checker.Check(url)
	}
}
