package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleEventName() {
	topics := json.RawMessage(`[{"symbol":"transfer"},{"address":"GABC"}]`)
	name := decode.EventName(topics)
	fmt.Println(name)
	// Output:
	// transfer
}
