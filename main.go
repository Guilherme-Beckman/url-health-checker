package main

import (
	"github.com/guilherme-beckman/url-health-checker/benchmark"
	"github.com/guilherme-beckman/url-health-checker/reader"
)

// quando main acaba, todas as go routines morrem
func main() {
	// const N = 369
	//
	// // buffer nesse caso nem importa
	// // porque o gargalo e http
	// jobsCh := make(chan string)
	// resutlCh := make(chan checker.Result)
	// // Contador de goroutines
	// var wg sync.WaitGroup
	// // Soma ao contador
	// wg.Add(N)
	//
	urls := reader.Read("valid_urls.txt")
	// fmt.Println(len(urls))
	benchmark.WorkPoolBenchmark(urls)
	//
	// for range N {
	// 	go func() {
	// 		// quando a funcao terminar de rodar todos esse processas
	// 		// subtrair do contador
	// 		// mesma variavel de main capturada por closure
	// 		defer wg.Done()
	// 		url.UrlWorker(jobsCh, resutlCh)
	// 	}()
	// }
	// go func() {
	// 	wg.Wait()
	// 	close(resutlCh)
	// }()
	//
	// for i := range len(urls) {
	// 	fmt.Println(urls[i])
	// 	jobsCh <- urls[i]
	// }
	//
	// close(jobsCh)
	//
	// for result := range resutlCh {
	// 	fmt.Printf("%+v\n", result)
	// }
}
