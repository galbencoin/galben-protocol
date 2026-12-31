// Byte order of the encoded fields.

package protocol

import (
	"bytes"
	"testing"
)

func TestBinaryFields(t *testing.T) {
	var e Encoder
	e.Uint16(0x0203)
	e.Uint64(0x08090a0b0c0d0e0f)
	want := []byte{2, 3, 8, 9, 10, 11, 12, 13, 14, 15}
	if !bytes.Equal(e, want) {
		t.Fatalf("%x", e)
	}
}
