package main

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/guilherme-beckman/url-health-checker/checker"
	"github.com/guilherme-beckman/url-health-checker/reader"
	"github.com/guilherme-beckman/url-health-checker/url"
)

// quando main acaba, todas as go routines morrem

func main() {
	defaultClient := &http.Client{}
	jobsCh := make(chan string)
	resutlCh := make(chan checker.Result)

	// Contador de goroutines
	var wg sync.WaitGroup

	// Soma ao contador

	urls := reader.Read("valid_urls.txt")

	N := 500

	wg.Add(N)
	for range N {
		go func() {
			// quando a funcao terminar de rodar todos esse processas
			// subtrair do contador
			// mesma variavel de main capturada por closure
			defer wg.Done()
			url.UrlWorker(jobsCh, resutlCh, defaultClient)
		}()
	}

	go func() {
		wg.Wait()
		close(resutlCh)
	}()

	for i := range len(urls) {
		jobsCh <- urls[i]
	}

	close(jobsCh)

	for result := range resutlCh {
		fmt.Printf("%+v\n", result)
	}
}
