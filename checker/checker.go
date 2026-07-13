package checker

import (
	"net/http"
	"time"
)

func Check(url string) Result {
	result := Result{}
	result.URL = url

	start := time.Now()

	// resp can be nil
	resp, err := http.Get(url)

	t := time.Now()

	result.TimeElapsed = t.Sub(start)

	if err != nil {
		result.Err = err
		return result
	}

	defer resp.Body.Close()
	result.Code = uint(resp.StatusCode)

	return result
}
