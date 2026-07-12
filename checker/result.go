package checker

import "time"

type Result struct {
	URL         string
	TimeElapsed time.Duration
	Err         error
	Code        uint
}
