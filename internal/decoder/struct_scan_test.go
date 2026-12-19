package decoder

import (
	"encoding/binary"
	"math/bits"
	"testing"
)

func TestSpecialKeyBytesFirstMatch(t *testing.T) {
	for lane := range 8 {
		for c := range 256 {
			for _, fill := range []byte{'a', '#', ']', ' ', 0xff} {
				var word [8]byte
				for i := range word {
					word[i] = fill
				}
				word[lane] = byte(c)
				want := len(word)
				for i, b := range word {
					if b < 0x20 || b >= 0x80 || b == '"' || b == '\\' {
						want = i
						break
					}
				}
				got := bits.TrailingZeros64(specialKeyBytes(binary.LittleEndian.Uint64(word[:]))) / 8
				if got != want {
					t.Fatalf("word %x: first stop at %d, want %d", word, got, want)
				}
			}
		}
	}
}
