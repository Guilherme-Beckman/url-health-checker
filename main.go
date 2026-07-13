package main

import (
	"fmt"
	"sync"

	"github.com/guilherme-beckman/url-health-checker/checker"
	"github.com/guilherme-beckman/url-health-checker/url"
)

func main() {
	const N = 3
	jobsCh := make(chan string, 100)
	resutlCh := make(chan checker.Result, 100)
	var wg sync.WaitGroup
	wg.Add(N)

	urls := []string{
		"https://www.google.com",
		"https://www.not-found.com",
		"https://jjj.aaa.if",
	}

	for range N {
		go func() {
			defer wg.Done()
			url.UrlWorker(jobsCh, resutlCh)
		}()
	}
	go func() {
		wg.Wait()
		close(resutlCh)
	}()

	jobsCh <- urls[0]
	jobsCh <- urls[1]
	jobsCh <- urls[2]
	close(jobsCh)

	for result := range resutlCh {
		fmt.Printf("%+v\n", result)
	}
}
