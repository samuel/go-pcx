package dcx

import (
	"bufio"
	"io"
)

// A Reader gives access to the pages of a DCX file, in any order. It's safe for concurrent use if the underlying
// [io.ReaderAt] is.
type Reader struct {
	r       io.ReaderAt
	size    int64
	offsets []int64
}

// NewReader reads the list of pages from r, which has the given size in bytes. It doesn't check the pages themselves, so the
// others can still be read if one is damaged.
func NewReader(r io.ReaderAt, size int64) (*Reader, error) {
	offsets, _, err := readTable(bufio.NewReader(io.NewSectionReader(r, 0, size)))
	if err != nil {
		return nil, err
	}
	return &Reader{r: r, size: size, offsets: offsets}, nil
}

// NumPages returns the number of pages, which is at least one.
func (r *Reader) NumPages() int {
	return len(r.offsets)
}

// Page returns the PCX file of a page. The first page is 0. It panics if there's no such page.
//
// Every call returns a new reader, which starts at the beginning. If the file ends before the page, the reader is empty. There
// may be other data after the image, which package pcx ignores.
func (r *Reader) Page(i int) *io.SectionReader {
	start := min(r.offsets[i], r.size)
	end := r.size
	if next, ok := nextOffset(r.offsets, start); ok {
		end = min(next, end)
	}
	return io.NewSectionReader(r.r, start, end-start)
}
