package reader

import (
	"bufio"
	"fmt"
	"os"
)

func Read(filepath string) []string {
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Printf("error while reading the file: %v", err)
	}

	scanner := bufio.NewScanner(file)

	urls := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		urls = append(urls, line)
	}
	return urls
}
