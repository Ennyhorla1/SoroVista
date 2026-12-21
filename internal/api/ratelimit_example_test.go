package api_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleNewRateLimiter() {
	limiter := api.NewRateLimiter(api.RateLimitConfig{
		RPS:   10,
		Burst: 5,
	})

	fmt.Println(limiter != nil)
	// Output:
	// true
}
