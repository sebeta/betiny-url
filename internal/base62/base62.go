package base62

import (
	"fmt"
	"strings"
)

// alphabet is the ordered set of characters used to encode and decode; each
// character's position is the digit it represents.
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode converts a non-negative int64 number into a base 62 string.
func Encode(num int64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	var buf [11]byte // Enough for any int64 in base 62
	i := len(buf)

	for num > 0 {
		i--
		buf[i] = alphabet[num%62]
		num /= 62
	}

	return string(buf[i:])
}

// Decode converts a base 62 string back into an int64 number.
func Decode(code string) (int64, error) {
	var num int64
	for i := 0; i < len(code); i++ {
		idx := strings.IndexByte(alphabet, code[i])
		if idx == -1 {
			return 0, fmt.Errorf("invalid character %q in base 62 string", code[i])
		}
		num = num*62 + int64(idx)
	}

	return num, nil
}
