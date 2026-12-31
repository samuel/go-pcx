package dcx

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// A Writer writes a DCX file. It keeps the pages in memory until Close, because their offsets are at the start of the file.
type Writer struct {
	w       io.Writer
	pages   bytes.Buffer
	offsets []int64
	closed  bool
}

// NewWriter returns a Writer that writes a file to w.
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

// Create adds a page. The caller has to write a PCX file to the returned writer, for example with pcx.Encode, before the next
// call to Create or Close.
func (w *Writer) Create() (io.Writer, error) {
	if w.closed {
		return nil, errClosed
	}
	if err := w.checkPage(); err != nil {
		return nil, err
	}
	if len(w.offsets) == MaxPages {
		return nil, fmt.Errorf("dcx: more than %d pages", MaxPages)
	}
	offset := int64(dataOffset) + int64(w.pages.Len())
	if offset > math.MaxUint32 {
		return nil, errors.New("dcx: file is too large")
	}
	w.offsets = append(w.offsets, offset)
	return &pageWriter{w: w, page: len(w.offsets)}, nil
}

// Close writes the file. It doesn't close the underlying writer. A file needs at least one page.
func (w *Writer) Close() error {
	if w.closed {
		return errClosed
	}
	if len(w.offsets) == 0 {
		return errors.New("dcx: no pages")
	}
	if err := w.checkPage(); err != nil {
		return err
	}
	w.closed = true
	// Some programs expect the first page after a table of the full size.
	header := make([]byte, dataOffset)
	copy(header, magic)
	for i, offset := range w.offsets {
		//nolint:gosec // G115: Create checks the offset.
		binary.LittleEndian.PutUint32(header[len(magic)+i*offsetSize:], uint32(offset))
	}
	if _, err := w.w.Write(header); err != nil {
		return err
	}
	_, err := w.pages.WriteTo(w.w)
	return err
}

var errClosed = errors.New("dcx: writer is closed")

// checkPage returns an error if nothing was written to the last page. It would have the same offset as the next one.
func (w *Writer) checkPage() error {
	n := len(w.offsets)
	if n > 0 && w.offsets[n-1] == int64(dataOffset)+int64(w.pages.Len()) {
		return fmt.Errorf("dcx: page %d is empty", n-1)
	}
	return nil
}

type pageWriter struct {
	w    *Writer
	page int // number of pages when this was the last one
}

func (p *pageWriter) Write(b []byte) (int, error) {
	if p.w.closed || p.page != len(p.w.offsets) {
		return 0, errors.New("dcx: write to a finished page")
	}
	return p.w.pages.Write(b)
}
