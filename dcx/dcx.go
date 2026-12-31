// Package dcx reads and writes DCX files, which have up to 1023 PCX images. Fax programs used them for documents with several
// pages.
//
// A [Reader] has all pages of a file, and a [Writer] makes a new file. Both handle a page as a complete PCX file, to use with
// the functions of package pcx. So pages can also be copied without decoding them.
//
// Importing the package registers the format with the image package, which decodes the first page.
package dcx

import (
	"bufio"
	"encoding/binary"
	"errors"
	"image"
	"io"

	"samuelks.com/pcx"
)

// MaxPages is the largest number of pages in a file.
const MaxPages = 1023

const (
	magic = "\xb1\x68\xde\x3a"
	// offsetSize is the size of an entry in the table of page offsets.
	offsetSize = 4
	// dataOffset is where the first page starts if the table has its full size, including the zero after the last offset.
	dataOffset = len(magic) + (MaxPages+1)*offsetSize
)

func init() {
	image.RegisterFormat("dcx", magic, Decode, DecodeConfig)
}

// Decode returns the image of the first page. See [pcx.Decode] for its type and the errors. Use a [Reader] for other pages.
func Decode(r io.Reader) (image.Image, error) {
	page, err := firstPage(r)
	if err != nil {
		return nil, err
	}
	return pcx.Decode(page)
}

// DecodeConfig returns the color model and size of the first page without decoding it. See [pcx.DecodeConfig].
func DecodeConfig(r io.Reader) (image.Config, error) {
	page, err := firstPage(r)
	if err != nil {
		return image.Config{}, err
	}
	return pcx.DecodeConfig(page)
}

// firstPage returns the PCX file of the first page.
func firstPage(r io.Reader) (io.Reader, error) {
	br := bufio.NewReader(r)
	offsets, size, err := readTable(br)
	if err != nil {
		return nil, err
	}
	first := offsets[0]
	if first < size {
		return nil, pcx.FormatError("invalid page offset")
	}
	if _, err := io.CopyN(io.Discard, br, first-size); err != nil {
		return nil, unexpectedEOF(err)
	}
	if end, ok := nextOffset(offsets, first); ok {
		return io.LimitReader(br, end-first), nil
	}
	return br, nil
}

// readTable returns the offset of each page, which is at least one, and the number of bytes that it read.
func readTable(r io.Reader) (offsets []int64, size int64, err error) {
	var b [offsetSize]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return nil, 0, unexpectedEOF(err)
	}
	if string(b[:]) != magic {
		return nil, 0, pcx.FormatError("not a DCX file")
	}
	size = int64(len(b))
	// The table can be shorter than the maximum. It ends with a zero, or where the first page in the file starts.
	var start int64
	for len(offsets) < MaxPages && (start == 0 || size < start) {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, 0, unexpectedEOF(err)
		}
		size += int64(len(b))
		offset := int64(binary.LittleEndian.Uint32(b[:]))
		if offset == 0 {
			break
		}
		offsets = append(offsets, offset)
		if start == 0 || offset < start {
			start = offset
		}
	}
	if len(offsets) == 0 {
		return nil, 0, pcx.FormatError("no pages")
	}
	return offsets, size, nil
}

// nextOffset returns the smallest offset after the given one, if there is one. The pages can be in any order.
func nextOffset(offsets []int64, offset int64) (next int64, ok bool) {
	for _, v := range offsets {
		if v > offset && (!ok || v < next) {
			next, ok = v, true
		}
	}
	return next, ok
}

func unexpectedEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
