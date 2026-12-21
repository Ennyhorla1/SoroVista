package api

import (
	"fmt"
)

func ExampleNewRateLimiter() {
	limiter := NewRateLimiter(10)
	fmt.Println(limiter != nil)
	// Output:
	// true
}
