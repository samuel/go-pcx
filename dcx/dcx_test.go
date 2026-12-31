package dcx

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"testing"

	"samuelks.com/pcx"
)

// page returns a PCX file of the given width.
func page(t testing.TB, width int) []byte {
	t.Helper()
	m := image.NewPaletted(image.Rect(0, 0, width, 3), color.Palette{color.Black, color.White})
	m.Pix[1] = 1
	var b bytes.Buffer
	if err := pcx.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// file returns a DCX file with a table of offsets, followed by data.
func file(offsets []uint32, data ...[]byte) []byte {
	b := []byte(magic)
	for _, v := range offsets {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	return append(b, bytes.Join(data, nil)...)
}

func TestDecode(t *testing.T) {
	a, b := page(t, 10), page(t, 20)
	size := func(b []byte) uint32 { return uint32(len(b)) } //nolint:gosec // G115: the pages are small.
	full := make([]uint32, MaxPages+1)
	full[0] = 4100
	for name, tc := range map[string]struct {
		file  []byte
		width int
	}{
		"one page":         {file([]uint32{12, 0}, a), 10},
		"full table":       {file(full, a), 10},
		"two pages":        {file([]uint32{16, 16 + size(a), 0}, a, b), 10},
		"other order":      {file([]uint32{16 + size(a), 16, 0}, a, b), 20},
		"no zero":          {file([]uint32{8}, a), 10},
		"space after zero": {file([]uint32{20, 0, 1, 2}, a), 10},
	} {
		m, format, err := image.Decode(bytes.NewReader(tc.file))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if format != "dcx" {
			t.Errorf("%s: format = %q", name, format)
		}
		if got := m.Bounds().Size(); got != image.Pt(tc.width, 3) {
			t.Errorf("%s: size = %v, want width %d", name, got, tc.width)
		}
		if got := m.At(1, 0); got != color.White {
			t.Errorf("%s: pixel = %v, want white", name, got)
		}
		cfg, err := DecodeConfig(bytes.NewReader(tc.file))
		if err != nil || cfg.Width != tc.width || cfg.Height != 3 {
			t.Errorf("%s: config = %v, %v", name, cfg, err)
		}
	}
}

// The first page has no palette, and the second starts with the byte that would mark one.
func TestDecodePageEnd(t *testing.T) {
	var b bytes.Buffer
	gray := image.NewGray(image.Rect(0, 0, 4, 1))
	gray.Pix = []byte{1, 2, 3, 4}
	if err := pcx.Encode(&b, gray); err != nil {
		t.Fatal(err)
	}
	first := b.Bytes()[:128+4]
	next := bytes.Repeat([]byte{0x0c}, 1000)
	m, err := Decode(bytes.NewReader(file([]uint32{16, 16 + 132, 0}, first, next)))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := m.(*image.Gray); !ok || !bytes.Equal(got.Pix, gray.Pix) {
		t.Errorf("got %T, want the gray image", m)
	}
}

func TestDecodeErrors(t *testing.T) {
	var format pcx.FormatError
	for name, b := range map[string][]byte{
		"signature":        []byte("none"),
		"no pages":         file([]uint32{0}),
		"offset too small": file([]uint32{4, 0}),
	} {
		if _, err := Decode(bytes.NewReader(b)); !errors.As(err, &format) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	for name, b := range map[string][]byte{
		"empty":           nil,
		"no table":        []byte(magic),
		"missing page":    file([]uint32{100, 0}),
		"incomplete page": file([]uint32{12, 0}, page(t, 10)[:100]),
	} {
		if _, err := Decode(bytes.NewReader(b)); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

func FuzzDecode(f *testing.F) {
	a := page(f, 10)
	f.Add(file([]uint32{12, 0}, a))
	f.Add(file([]uint32{16, 16 + 100, 0}, a, a))
	f.Fuzz(func(t *testing.T, data []byte) {
		r, readerErr := NewReader(bytes.NewReader(data), int64(len(data)))
		if readerErr == nil {
			for i := range r.NumPages() {
				page := r.Page(i)
				if page.Size() < 0 || page.Size() > int64(len(data)) {
					t.Fatalf("page %d has size %d", i, page.Size())
				}
			}
		}

		cfg, err := DecodeConfig(bytes.NewReader(data))
		if err == nil && int64(cfg.Width)*int64(cfg.Height) > 1<<20 {
			return
		}
		m, decodeErr := Decode(bytes.NewReader(data))
		if decodeErr != nil {
			return
		}
		if err != nil {
			t.Fatalf("Decode succeeded, but DecodeConfig failed: %v", err)
		}
		if got := m.Bounds().Size(); got != image.Pt(cfg.Width, cfg.Height) {
			t.Fatalf("size = %v, config = %v", got, cfg)
		}
		if readerErr != nil {
			t.Fatalf("Decode succeeded, but NewReader failed: %v", readerErr)
		}
		first, err := pcx.Decode(r.Page(0))
		if err != nil {
			t.Fatalf("Decode succeeded, but the first page failed: %v", err)
		}
		if first.Bounds() != m.Bounds() {
			t.Fatalf("bounds of the first page = %v, want %v", first.Bounds(), m.Bounds())
		}
	})
}

func TestSamples(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "samples", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skip("no sample files")
	}
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(name), err)
			continue
		}
		for i := range r.NumPages() {
			if _, err := pcx.Decode(r.Page(i)); err != nil {
				t.Errorf("%s: page %d: %v", filepath.Base(name), i, err)
			}
		}
	}
}
