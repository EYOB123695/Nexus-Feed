package ingestion

import "testing"

func TestParseTopLevel(t *testing.T) {
	tests := []struct {
		name, price, quantity string
		wantLevels            int
		wantErr               bool
	}{
		{"valid", "100.5", "2", 1, false},
		{"empty side", "0.00", "0.00", 0, false},
		{"bad price", "abc", "1", 0, true},
		{"bad quantity", "1", "", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			levels, err := parseTopLevel(tt.price, tt.quantity)
			if len(levels) != tt.wantLevels || (err != nil) != tt.wantErr {
				t.Errorf("got %v, %v", levels, err)
			}
		})
	}
}
