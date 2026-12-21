package api

import (
	"fmt"
)

func ExampleNewRateLimiter() {
	limiter := NewRateLimiter(RateLimitConfig{})
	fmt.Println(limiter != nil)
	// Output:
	// true
}
