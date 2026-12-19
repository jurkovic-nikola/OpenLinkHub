package requests

import (
	"strings"
	"testing"
)

func TestProcessManualChangeSpeedRequiresValue(t *testing.T) {
	for _, body := range []string{
		`{"deviceId":"abc123","channelId":0}`,
		`{"deviceId":"abc123","channelId":0,"value":null}`,
	} {
		res := processManualChangeSpeedBody(strings.NewReader(body))
		if res.Status != 0 {
			t.Fatalf("body %s: Status = %d, want 0", body, res.Status)
		}
	}
}
