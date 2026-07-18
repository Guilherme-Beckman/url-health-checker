// Package checker
package checker

import (
	"context"
	"net/http"
	"time"
)

func Check(ctx context.Context, url string, timeout time.Duration, client *http.Client) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)

	defer cancel()

	result := Result{}
	result.URL = url

	start := time.Now()

	// resp can be nil
	reqP, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		result.TimeElapsed = time.Now().Sub(start)
		result.Err = err
		return result
	}
	resP, err := client.Do(reqP)

	//resP.Body.Close()
	t := time.Now()

	result.TimeElapsed = t.Sub(start)

	if err != nil {
		result.Err = err
		return result
	}
	defer resP.Body.Close()

	result.Code = uint(resP.StatusCode)

	return result
}
