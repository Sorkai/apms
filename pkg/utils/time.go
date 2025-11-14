package utils

import "time"

// SecondsToDuration converts seconds to time.Duration, defaulting to hour when input invalid.
func SecondsToDuration(seconds int64) time.Duration {
	if seconds <= 0 {
		seconds = 3600
	}
	return time.Duration(seconds) * time.Second
}
