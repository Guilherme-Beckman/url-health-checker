package main

import "fmt"

func main() {
	urls := []string{
		"www.google.com",
		"www.not-found.com",
		"jjj.aaa.if",
	}

	for _, url := range urls {
		fmt.Println(url)
	}
}
