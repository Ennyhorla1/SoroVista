package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleEventName() {
	var topics json.RawMessage = []byte(`[{"symbol":"transfer"}]`)
	name := decode.EventName(topics)
	fmt.Println(name)
	// Output:
	// transfer
}
