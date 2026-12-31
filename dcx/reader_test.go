package dcx

import (
	"bytes"
	"errors"
	"image"
	"io"
	"testing"

	"samuelks.com/pcx"
)

func TestReader(t *testing.T) {
	a, b, c := page(t, 10), page(t, 20), page(t, 30)
	// The pages aren't in the order of the file, and the last one is missing.
	startA := 24
	startB := startA + len(a)
	startC := startB + len(b)
	var offsets []uint32
	for _, v := range []int{startC, startA, startB, startC + len(c) + 100, 0} {
		offsets = append(offsets, uint32(v)) //nolint:gosec // G115: the pages are small.
	}
	data := file(offsets, a, b, c)
	r, err := NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.NumPages(); got != 4 {
		t.Fatalf("%d pages, want 4", got)
	}
	for i, want := range [][]byte{c, a, b, nil} {
		for range 2 { // each call starts at the beginning
			got, err := io.ReadAll(r.Page(i))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("page %d has %d bytes, which differ from the %d expected ones", i, len(got), len(want))
			}
		}
	}
	if _, err := pcx.Decode(r.Page(3)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("missing page: error = %v", err)
	}
}

func TestReaderErrors(t *testing.T) {
	var format pcx.FormatError
	for name, b := range map[string][]byte{
		"signature": []byte("none"),
		"no pages":  file([]uint32{0}),
	} {
		if _, err := NewReader(bytes.NewReader(b), int64(len(b))); !errors.As(err, &format) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	for name, b := range map[string][]byte{
		"empty":            nil,
		"incomplete table": file([]uint32{100, 200}),
	} {
		if _, err := NewReader(bytes.NewReader(b), int64(len(b))); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

func TestWriter(t *testing.T) {
	pages := [][]byte{page(t, 10), page(t, 20), page(t, 30)}
	var b bytes.Buffer
	w := NewWriter(&b)
	for _, p := range pages {
		pw, err := w.Create()
		if err != nil {
			t.Fatal(err)
		}
		// In two parts, like an encoder.
		if _, err := pw.Write(p[:100]); err != nil {
			t.Fatal(err)
		}
		if _, err := pw.Write(p[100:]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	r, err := NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.NumPages(); got != len(pages) {
		t.Fatalf("%d pages, want %d", got, len(pages))
	}
	for i, want := range pages {
		got, err := io.ReadAll(r.Page(i))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("page %d differs: %v", i, err)
		}
	}
	m, _, err := image.Decode(&b)
	if err != nil || m.Bounds().Dx() != 10 {
		t.Errorf("image.Decode: %v", err)
	}
}

func TestWriterMaxPages(t *testing.T) {
	p := page(t, 10)
	var b bytes.Buffer
	w := NewWriter(&b)
	for range MaxPages {
		pw, err := w.Create()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pw.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.Create(); err == nil {
		t.Error("no error for too many pages")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.NumPages(); got != MaxPages {
		t.Errorf("%d pages, want %d", got, MaxPages)
	}
	if got, err := io.ReadAll(r.Page(MaxPages - 1)); err != nil || !bytes.Equal(got, p) {
		t.Errorf("the last page differs: %v", err)
	}
}

func TestWriterErrors(t *testing.T) {
	if err := NewWriter(io.Discard).Close(); err == nil {
		t.Error("no error without pages")
	}

	w := NewWriter(io.Discard)
	first, err := w.Create()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Create(); err == nil {
		t.Error("Create: no error after an empty page")
	}
	if err := w.Close(); err == nil {
		t.Error("Close: no error after an empty page")
	}
	if _, err := first.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	second, err := w.Create()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Write([]byte{1}); err == nil {
		t.Error("no error for a write to the previous page")
	}
	if _, err := second.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Write([]byte{1}); err == nil {
		t.Error("no error for a write after Close")
	}
	if _, err := w.Create(); err == nil {
		t.Error("no error for Create after Close")
	}
	if err := w.Close(); err == nil {
		t.Error("no error for a second Close")
	}

	w = NewWriter(failingWriter{})
	pw, err := w.Create()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pw.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); !errors.Is(err, errFailed) {
		t.Errorf("Close = %v, want the error of the writer", err)
	}
}

var errFailed = errors.New("failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFailed }
