// Binary fields and incomplete reads.

package protocol

import (
	"bytes"
	"io"
	"testing"
)

func TestBinaryFields(t *testing.T) {
	var e Encoder
	e.Uint8(1)
	e.Uint16(0x0203)
	e.Uint32(0x04050607)
	e.Uint64(0x08090a0b0c0d0e0f)
	if err := e.Fixed([]byte{0}, 2); err != ErrFieldSize {
		t.Fatal(err)
	}
	if err := e.Fixed([]byte{0, 16}, 2); err != nil {
		t.Fatal(err)
	}
	want := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0, 16}
	if !bytes.Equal(e, want) {
		t.Fatalf("%x", e)
	}
	d := NewDecoder(e)
	if v, err := d.Uint8(); v != 1 || err != nil {
		t.Fatal(v, err)
	}
	if v, err := d.Uint16(); v != 0x0203 || err != nil {
		t.Fatal(v, err)
	}
	if v, err := d.Uint32(); v != 0x04050607 || err != nil {
		t.Fatal(v, err)
	}
	if v, err := d.Uint64(); v != 0x08090a0b0c0d0e0f || err != nil {
		t.Fatal(v, err)
	}
	if err := d.Finish(); err != ErrTrailingData {
		t.Fatal(err)
	}
	if err := d.Fixed(make([]byte, 3)); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
	var dst [2]byte
	if err := d.Fixed(dst[:]); err != nil || dst != [2]byte{0, 16} {
		t.Fatal(dst, err)
	}
	if err := d.Finish(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Uint8(); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
	if _, err := NewDecoder(e[:1]).Uint16(); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
	if _, err := NewDecoder(e[:3]).Uint32(); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
	if _, err := NewDecoder(e[:7]).Uint64(); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
}
