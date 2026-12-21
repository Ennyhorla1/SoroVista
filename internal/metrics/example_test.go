package metrics_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/metrics"
)

func ExampleNew() {
	m := metrics.New()
	m.RecordEvents(42)
	fmt.Println("metrics created")
	// Output:
	// metrics created
}
