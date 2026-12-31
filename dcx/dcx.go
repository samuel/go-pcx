// Package dcx decodes DCX files, which have one or more PCX images. Fax programs used them for documents with several pages.
//
// Importing the package registers the format with the image package.
package dcx

import (
	"encoding/binary"
	"errors"
	"image"
	"io"

	"samuelks.com/pcx"
)

const (
	magic = "\xb1\x68\xde\x3a"
	// maxPages is the largest number of offsets. A zero follows the last one.
	maxPages = 1023
)

func init() {
	image.RegisterFormat("dcx", magic, Decode, DecodeConfig)
}

// Decode returns the image of the first page. See [pcx.Decode] for its type and the errors.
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
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return nil, unexpectedEOF(err)
	}
	if string(b[:]) != magic {
		return nil, pcx.FormatError("not a DCX file")
	}
	// The table has the offset of each page. It can be shorter than the maximum, and even lack the zero at the end if the
	// first page follows it.
	pos := int64(len(b))
	var first int64
	end := int64(-1) // the start of the page after the first one in the file, if there is one
	for range maxPages + 1 {
		if first != 0 && pos >= first {
			break
		}
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, unexpectedEOF(err)
		}
		pos += int64(len(b))
		offset := int64(binary.LittleEndian.Uint32(b[:]))
		if offset == 0 {
			break
		}
		if first == 0 {
			first = offset
		} else if offset > first && (end < 0 || offset < end) {
			end = offset
		}
	}
	if first == 0 {
		return nil, pcx.FormatError("no pages")
	}
	if first < pos {
		return nil, pcx.FormatError("invalid page offset")
	}
	if _, err := io.CopyN(io.Discard, r, first-pos); err != nil {
		return nil, unexpectedEOF(err)
	}
	if end < 0 {
		return r, nil
	}
	// The palette of a page is optional, so the decoder must not look for it in the next page.
	return io.LimitReader(r, end-first), nil
}

func unexpectedEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
