package benchmark

import (
	"fmt"
	"sync"
	"time"

	"github.com/guilherme-beckman/url-health-checker/checker"
	"github.com/guilherme-beckman/url-health-checker/url"
)

func WorkPoolBenchmark(urls []string) int {
	bestWorkers := 0
	bestTime := time.Duration(1<<63 - 1)

	for workers := 1024; workers <= 1024; workers *= 2 {
		start := time.Now()

		jobsCh := make(chan string)
		resultCh := make(chan checker.Result)

		var wg sync.WaitGroup
		wg.Add(workers)

		// Cria os workers
		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				url.UrlWorker(jobsCh, resultCh)
			}()
		}

		// Fecha o canal de resultados quando todos os workers terminarem
		go func() {
			wg.Wait()
			close(resultCh)
		}()

		// Envia as URLs
		go func() {
			for _, u := range urls {
				jobsCh <- u
			}
			close(jobsCh)
		}()

		// Consome todos os resultados
		for range resultCh {
		}

		elapsed := time.Since(start)

		fmt.Printf("%4d workers -> %v\n", workers, elapsed)

		if elapsed < bestTime {
			bestTime = elapsed
			bestWorkers = workers
		}
	}

	fmt.Printf("\nMelhor configuração: %d workers (%v)\n", bestWorkers, bestTime)

	return bestWorkers
}
