package main

import "testing"

func TestSerialToFloat(t *testing.T) {
	tests := []struct {
		name   string
		serial string
		want   float64
	}{
		{name: "empty", serial: "", want: float64(0xcbf29ce484222325)},
		{name: "known value", serial: "hello", want: float64(0xa430d84680aabd0b)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serialToFloat(tt.serial)
			if err != nil {
				t.Fatalf("serialToFloat(%q) returned error: %v", tt.serial, err)
			}
			if got != tt.want {
				t.Errorf("serialToFloat(%q) = %v, want %v", tt.serial, got, tt.want)
			}
		})
	}
}
