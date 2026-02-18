package poker

import "testing"

func TestDisplayRange(t *testing.T) {
	ranges := BaselineOpenRanges()

	// Just verify it doesn't panic
	t.Log("UTG Range:")
	DisplayRange(ranges[UTG], "UTG Open Range")

	t.Log("BTN Range:")
	DisplayRange(ranges[BTN], "BTN Open Range")
}

func TestFormatEntry(t *testing.T) {
	tests := []struct {
		entry RangeEntry
		label string
	}{
		{RangeEntry{RaiseFreq: 1.0}, "AA"},
		{RangeEntry{CallFreq: 1.0}, "AKs"},
		{RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}, "QQ"},
		{RangeEntry{}, "72o"},
	}
	for _, tt := range tests {
		result := formatEntry(tt.entry, tt.label)
		if result == "" {
			t.Errorf("formatEntry returned empty for %s", tt.label)
		}
	}
}
