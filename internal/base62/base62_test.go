package base62

import (
	"math"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		num  int64
		want string
	}{
		{0, "0"},
		{9, "9"},
		{10, "a"},
		{61, "Z"},
		{62, "10"},
		{3843, "ZZ"},
	}

	for _, tt := range tests {
		if got := Encode(tt.num); got != tt.want {
			t.Errorf("Encode(%d) = %q, want %q", tt.num, got, tt.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, num := range []int64{0, 1, 61, 62, 12345, 987654321, math.MaxInt64} {
		code := Encode(num)
		got, err := Decode(code)
		if err != nil {
			t.Fatalf("Decode(%q) returned error: %v", code, err)
		}
		if got != num {
			t.Errorf("Decode(Encode(%d)) = %d", num, got)
		}
	}
}

func TestDecodeInvalidCharacter(t *testing.T) {
	for _, code := range []string{"abc-1", "hola!", "ñ"} {
		if _, err := Decode(code); err == nil {
			t.Errorf("Decode(%q) expected an error, got nil", code)
		}
	}
}
