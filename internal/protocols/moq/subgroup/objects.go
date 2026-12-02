package subgroup

import (
	"fmt"
	"io"
)

// Objects is a list of subgroup objects.
type Objects []Object

func (os *Objects) Read(r io.Reader, h *Header) error {
	// for the moment, support reading a single object only.

	var o1 Object
	err := o1.read(r, h)
	if err != nil {
		return err
	}
	*os = []Object{o1}

	if len(o1.Payload) == 0 {
		return fmt.Errorf("unexpected empty object")
	}

	var o2 Object
	err = o2.read(r, h)
	if err != nil {
		return err
	}

	if len(o2.Payload) != 0 {
		return fmt.Errorf("unexpected second object")
	}

	return nil
}

func (os Objects) marshalSize(h *Header) int {
	n := 0

	for _, o := range os {
		n += o.marshalSize(h)
	}

	n += Object{Payload: nil}.marshalSize(h)

	return n
}

func (os Objects) marshalTo(buf []byte, h *Header) int {
	n := 0

	for _, o := range os {
		n += o.marshalTo(buf[n:], h)
	}

	n += Object{Payload: nil}.marshalTo(buf[n:], h)

	return n
}

// Marshal encodes Objects.
func (os Objects) Marshal(h *Header) []byte {
	buf := make([]byte, os.marshalSize(h))
	os.marshalTo(buf, h)
	return buf
}
