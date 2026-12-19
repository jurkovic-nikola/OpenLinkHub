package cduo

import "testing"

func TestGetTemperatureProbeTemperatureHandlesMissingChannel(t *testing.T) {
	d := &Device{
		Devices: map[int]*Devices{
			2: {IsTemperatureProbe: true, Temperature: 36.5},
		},
	}

	if got := d.getTemperatureProbeTemperature(1); got != 0 {
		t.Fatalf("missing channel: got %v, want 0", got)
	}
	if got := d.getTemperatureProbeTemperature(2); got != 36.5 {
		t.Fatalf("present probe: got %v, want 36.5", got)
	}
}
