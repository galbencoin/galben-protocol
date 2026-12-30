// Package protocol holds the definitions shared by every consensus module:
// network identity, block timing and the canonical binary encoding.
package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

// Errors reported by Encoder and Decoder for frames of the wrong size.
var (
	ErrTrailingData = errors.New("unexpected trailing data")
	ErrFieldSize    = errors.New("incorrect fixed field size")
)

// Encoder appends fields without length prefixes or padding.
type Encoder []byte

// Uint8, Uint16, Uint32 and Uint64 append integers in big-endian order.
func (e *Encoder) Uint8(v uint8)   { *e = append(*e, v) }
func (e *Encoder) Uint16(v uint16) { *e = binary.BigEndian.AppendUint16(*e, v) }
func (e *Encoder) Uint32(v uint32) { *e = binary.BigEndian.AppendUint32(*e, v) }
func (e *Encoder) Uint64(v uint64) { *e = binary.BigEndian.AppendUint64(*e, v) }

// Fixed also supports unsigned integers wider than 64 bits in wire order.
func (e *Encoder) Fixed(src []byte, size int) error {
	if len(src) != size {
		return ErrFieldSize
	}
	*e = append(*e, src...)
	return nil
}

// Decoder reads a single frame. A failed read does not consume any bytes.
type Decoder struct {
	data []byte
}

// NewDecoder reads from data without copying it.
func NewDecoder(data []byte) *Decoder {
	return &Decoder{data: data}
}

// take returns the next n bytes and advances past them. The result aliases
// the input, so callers copy or convert it before returning.
func (d *Decoder) take(n int) ([]byte, error) {
	if len(d.data) < n {
		return nil, io.ErrUnexpectedEOF
	}
	field := d.data[:n]
	d.data = d.data[n:]
	return field, nil
}

// Uint8 reads one byte.
func (d *Decoder) Uint8() (uint8, error) {
	b, err := d.take(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

// Uint16 reads two bytes in big-endian order.
func (d *Decoder) Uint16() (uint16, error) {
	b, err := d.take(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

// Uint32 reads four bytes in big-endian order.
func (d *Decoder) Uint32() (uint32, error) {
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

// Uint64 reads eight bytes in big-endian order.
func (d *Decoder) Uint64() (uint64, error) {
	b, err := d.take(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

// Fixed fills dst completely. Its length sets the size of the field.
func (d *Decoder) Fixed(dst []byte) error {
	b, err := d.take(len(dst))
	if err != nil {
		return err
	}
	copy(dst, b)
	return nil
}

// Finish requires that the whole frame has been read. Canonical decoders call
// it last to reject extra bytes.
func (d *Decoder) Finish() error {
	if len(d.data) != 0 {
		return ErrTrailingData
	}
	return nil
}
