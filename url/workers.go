package url

import (
	"fmt"

	"github.com/guilherme-beckman/url-health-checker/checker"
)

// worker thhat receives strings
func UrlWorker(urls <-chan string) {
	for url := range urls {
		fmt.Printf("%+v\n", checker.Check(url))
	}
}
