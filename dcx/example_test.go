package dcx_test

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"log"

	"samuelks.com/pcx"
	"samuelks.com/pcx/dcx"
)

// document returns a file with three pages of different sizes.
func document() *bytes.Reader {
	var b bytes.Buffer
	w := dcx.NewWriter(&b)
	for i := range 3 {
		page, err := w.Create()
		if err != nil {
			log.Fatal(err)
		}
		if err := pcx.Encode(page, image.NewGray(image.Rect(0, 0, 100*(i+1), 50))); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	return bytes.NewReader(b.Bytes())
}

func ExampleReader() {
	file := document()
	r, err := dcx.NewReader(file, file.Size())
	if err != nil {
		log.Fatal(err)
	}
	for i := range r.NumPages() {
		img, err := pcx.Decode(r.Page(i))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(img.Bounds().Size())
	}
	// Output:
	// (100,50)
	// (200,50)
	// (300,50)
}

// Reverse the pages without decoding them.
func ExampleWriter() {
	file := document()
	r, err := dcx.NewReader(file, file.Size())
	if err != nil {
		log.Fatal(err)
	}
	var out bytes.Buffer
	w := dcx.NewWriter(&out)
	for i := range r.NumPages() {
		page, err := w.Create()
		if err != nil {
			log.Fatal(err)
		}
		if _, err := io.Copy(page, r.Page(r.NumPages()-1-i)); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}

	cfg, err := dcx.DecodeConfig(&out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cfg.Width)
	// Output: 300
}
