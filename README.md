PCX Encoder/Decoder Package for Go
==================================

This package implements a PCX image decoder and encoder for Go.

Documentation: https://pkg.go.dev/samuelks.com/pcx

Installation
------------

```sh
go get samuelks.com/pcx
```

Usage
-----

Importing the package registers PCX with `image.Decode`, so a program that just needs
to read PCX files alongside other formats can import it for its side effects alone:

```go
import (
	"image"

	_ "samuelks.com/pcx"
)

func load(r io.Reader) (image.Image, error) {
	img, _, err := image.Decode(r)
	return img, err
}
```

Decoding and encoding directly:

```go
package main

import (
	"log"
	"os"

	"samuelks.com/pcx"
)

func main() {
	f, err := os.Open("in.pcx")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// The concrete type depends on the variant the file uses: *image.Paletted,
	// *image.Gray, *image.RGBA or *image.NRGBA. Use pcx.DecodeExtended instead to
	// also read the header metadata, such as DPI.
	img, err := pcx.Decode(f)
	if err != nil {
		log.Fatal(err)
	}

	out, err := os.Create("out.pcx")
	if err != nil {
		log.Fatal(err)
	}
	// pcx.Encode picks the PCX variant from the image's type and contents.
	if err := pcx.Encode(out, img); err != nil {
		log.Fatal(err)
	}
	if err := out.Close(); err != nil {
		log.Fatal(err)
	}
}
```

`pcx.Decode` reports a malformed file as a `pcx.FormatError` and a valid but
unimplemented variant as a `pcx.UnsupportedError`; a file that ends early is reported
as `io.ErrUnexpectedEOF`. `pcx.Encode` reports a caller mistake, such as bounds PCX
cannot represent, as a plain error.

Supported variants
------------------

| Bits per pixel | Planes | Decodes to | Palette |
|---|---|---|---|
| 8 | 1 | `*image.Paletted`, or `*image.Gray` when the file carries no palette and is marked grayscale | after the pixel data |
| 1, 2, 4 | 1 | `*image.Paletted` | header colormap (monochrome, CGA or EGA) |
| 1 | 2–4 | `*image.Paletted` | header colormap |
| 8 | 3 | `*image.RGBA` | — |
| 8 | 4 | `*image.NRGBA` (the fourth plane holds straight alpha) | — |

Uncompressed (non-RLE) PCX files are not supported.

DCX files
---------

A DCX file has up to 1023 PCX images, such as the pages of a fax. The package `samuelks.com/pcx/dcx` reads and writes them.
Each page is a complete PCX file, so all functions of `pcx` work with it:

```go
r, err := dcx.NewReader(file, size)
if err != nil {
	return err
}
for i := range r.NumPages() {
	img, err := pcx.Decode(r.Page(i))
	// ...
}
```

To write a file, add a page for each image:

```go
w := dcx.NewWriter(file)
for _, img := range images {
	page, err := w.Create()
	if err != nil {
		return err
	}
	if err := pcx.Encode(page, img); err != nil {
		return err
	}
}
return w.Close()
```

To copy a page without decoding it, use `io.Copy(page, r.Page(i))`.

Importing the package registers the format with `image.Decode`, which returns the first page, like `dcx.Decode`.

License
-------

MIT. See [LICENSE](LICENSE).
