package main

import (
	"sync"

	"github.com/guilherme-beckman/url-health-checker/url"
)

func main() {
	jobsCh := make(chan string, 100)

	var wg sync.WaitGroup
	wg.Add(1)

	urls := []string{
		"https://www.google.com",
		"https://www.not-found.com",
		"https://jjj.aaa.if",
	}

	go func() {
		defer wg.Done()
		url.UrlWorker(jobsCh)
	}()

	jobsCh <- urls[0]
	jobsCh <- urls[1]
	jobsCh <- urls[2]

	close(jobsCh)
	wg.Wait()
}
