package decode_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleTopicsValue() {
	var dec *decode.Decoder
	var topics []string
	var data string

	t, v, err := decode.TopicsValue(dec, topics, data)
	fmt.Printf("err: %v, t: %v, v: %v\n", err != nil, t, v)
	// Output:
	// err: true, t: [], v: <nil>
}
