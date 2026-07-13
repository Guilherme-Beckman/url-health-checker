package main

import (
	"fmt"
	"sync"

	"github.com/guilherme-beckman/url-health-checker/checker"
	"github.com/guilherme-beckman/url-health-checker/url"
)

// quando main acaba, todas as go routines morrem
func main() {
	const N = 3
	jobsCh := make(chan string, 3)
	resutlCh := make(chan checker.Result, 1)
	// Contador de goroutines
	var wg sync.WaitGroup
	// Soma ao contador
	wg.Add(N)

	urls := []string{
		"https://www.google.com",
		"https://www.not-found.com",
		"https://jjj.aaa.if",
	}

	for range N {
		go func() {
			// quando a funcao terminar de rodar todos esse processas
			// subtrair do contador
			// mesma variavel de main capturada por closure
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
