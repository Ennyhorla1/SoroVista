package decode_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleTopicsValue() {
	// A decoder to parse base64 XDR ScVal payloads when node JSON is absent.
	dec := decode.NewXDRDecoder()

	// An event with a base64-encoded XDR topic ("transfer" symbol) and value (u32 42).
	event := decode.RawEvent{
		Topic: []string{"AAAAFAAAAAZ0cmFuc2Zlcg=="},
		Value: "AAAAAQAAAAo=",
	}

	topics, value, err := decode.TopicsValue(dec, event)
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Printf("topics: %s\n", topics)
	fmt.Printf("value: %s\n", value)

	// Output:
	// topics: [{"symbol":"transfer"}]
	// value: {"u32":42}
}
