package metrics

import (
	"fmt"
)

func ExampleNew() {
	m := New()
	fmt.Println(m != nil)
	// Output:
	// true
}
