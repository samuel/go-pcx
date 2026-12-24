# PCX File Format Specification

## Overview

PCX (Personal Computer eXchange) is a raster image file format developed by ZSoft Corporation for their PC Paintbrush application. It was one of the first widely-used image formats for IBM PC-compatible computers and supports various color depths and compression.

The format uses Run-Length Encoding (RLE) compression and can represent images in multiple color modes including:
- Monochrome (1-bit)
- CGA 4-color
- EGA 16-color
- VGA 256-color
- 24-bit RGB true color
- 32-bit RGBA with alpha channel
- 8-bit grayscale

## File Structure

A PCX file consists of three main sections:

1. **Header** (128 bytes) - Contains image metadata and parameters
2. **Image Data** - RLE-compressed pixel data
3. **Extended Palette** (optional, 769 bytes) - Used for 256-color images

```
[128-byte Header]
[RLE-compressed Image Data]
[Optional: 0x0C + 768-byte Palette]
```

## Header Format

The PCX header is exactly 128 bytes and contains the following fields:

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| 0 | 1 | Manufacturer | Magic number, always 0x0A |
| 1 | 1 | Version | PCX version number (0-5) |
| 2 | 1 | Encoding | 1 = RLE compression |
| 3 | 1 | BitsPerPixel | Bits per pixel per plane (1, 2, 4, or 8) |
| 4-5 | 2 | XMin | Left edge of image (little-endian) |
| 6-7 | 2 | YMin | Top edge of image (little-endian) |
| 8-9 | 2 | XMax | Right edge of image (little-endian) |
| 10-11 | 2 | YMax | Bottom edge of image (little-endian) |
| 12-13 | 2 | HorzDPI | Horizontal DPI (little-endian) |
| 14-15 | 2 | VertDPI | Vertical DPI (little-endian) |
| 16-63 | 48 | EGA Palette | 16 RGB color palette (3 bytes per color) |
| 64 | 1 | Reserved | Should be 0 |
| 65 | 1 | NPlanes | Number of color planes (1, 3, or 4) |
| 66-67 | 2 | BytesPerLine | Bytes per scan line per plane (must be even) |
| 68 | 1 | PaletteInfo | 0=normal, 1=color/grayscale (PB4), 2=grayscale (pre-PB4) |
| 69 | 1 | Reserved | Should be 0 |
| 70-71 | 2 | HorzScreenSize | Horizontal screen size in pixels (PB4+) |
| 72-73 | 2 | VertScreenSize | Vertical screen size in pixels (PB4+) |
| 74-127 | 54 | Reserved | Should be all zeros |

### Image Dimensions

The actual image dimensions are calculated as:
- Width = (XMax - XMin) + 1
- Height = (YMax - YMin) + 1

The coordinates allow for images that don't start at (0,0), though most files use (0,0) as the origin.

## Version Information

The version byte (offset 1) indicates which version of PC Paintbrush created the file:

| Version | Description |
|---------|-------------|
| 0 | Version 2.5 of PC Paintbrush |
| 2 | Version 2.8 with palette information |
| 3 | Version 2.8 without palette information |
| 4 | PC Paintbrush for Windows |
| 5 | Version 3.0+ of PC Paintbrush and PC Paintbrush+, includes Publisher's Paintbrush and 24-bit PCX files |

Most modern PCX files use version 5.

## RLE Compression

PCX uses a simple Run-Length Encoding scheme to compress the image data:

### Encoding Rules

1. **Single Byte (value < 0xC0)**: If the byte value is less than 0xC0 and appears only once, it is stored as-is.

2. **Run Length**: If a byte repeats or has a value ≥ 0xC0, it is encoded as:
   - First byte: 0xC0 | run_length (where run_length is 1-63)
   - Second byte: the actual data value

The run length is stored in the lower 6 bits (0x3F mask), allowing for runs of 1 to 63 bytes.

### Encoding Algorithm

```
For each byte to encode:
  If byte repeats (up to 63 times) OR byte >= 0xC0:
    Output: 0xC0 | count
    Output: byte_value
  Else:
    Output: byte_value
```

### Decoding Algorithm

```
While not end of scanline:
  Read byte
  If byte >= 0xC0:
    count = byte & 0x3F
    Read next byte as value
    Output value 'count' times
  Else:
    Output byte once
```

## Image Types and Color Modes

The combination of BitsPerPixel (BPP) and NPlanes determines the image type:

### 1. Monochrome (1 bpp, 1 plane)

- 2 colors: black and white
- Palette: Black (0) and White (1)
- Each byte contains 8 pixels
- Pixels packed from MSB to LSB

### 2. 4-Color Paletted (2 bpp, 1 plane)

- 4 colors from palette
- Special handling for CGA 320×200 images
- Each byte contains 4 pixels (2 bits per pixel)
- Pixels packed from MSB to LSB

#### CGA 320×200 Special Case

For 320×200 images with 2 bpp and 1 plane, the format uses special CGA palette encoding:

Both encodings put the background color index in the upper nibble of colormap byte 0. They
differ in how the three remaining colors are selected.

**PC Paintbrush 3.0 Method:**
- Palette selection in byte 3 (bits 5-7), the rest of the second entry left zero:
  - Bit 7: color burst
  - Bit 6: palette
  - Bit 5: intensity
- Selects from 8 predefined CGA palettes (see the table below)

**PC Paintbrush 4.0 Method:**
- The second palette entry holds the approximate RGB of palette color 1 instead of flag bits
- Uses bytes 4 (G) and 5 (B) to determine palette:
  - Green palette if G > B
  - Bright palette if max(G, B) > 200
  - Results in 4 possible palettes (combinations of green/magenta and normal/bright)
- There is no color burst bit, so the burst palettes cannot be expressed

**Distinguishing the two:** the 3.0 method defines only bits 7-5 of byte 3 and writes nothing
else into the second entry, so if `byte3 & 0x1f`, `byte4` or `byte5` is non-zero, the entry
carries an RGB color and the 4.0 method applies. The PaletteInfo byte (offset 68) is not a
usable signal — PC Paintbrush 3.0 and later set it on any color file, CGA or not.

### 3. 8/16-Color Paletted (1 bpp, 2-4 planes) - Planar

- 4 colors (2 planes), 8 colors (3 planes), or 16 colors (4 planes)
- Colors defined in 48-byte EGA palette in header
- Bit-planar encoding: each plane is a separate bit of the color index

#### Planar Encoding

Image data is organized with all planes for each scanline grouped together:
```
Scanline 0 Plane 0
Scanline 0 Plane 1
Scanline 0 Plane 2
...
Scanline 1 Plane 0
Scanline 1 Plane 1
...
```

Each plane is 1 bit per pixel, packed 8 pixels per byte (MSB first). The bit from each plane combines to form the palette index.

Example for 16-color (4 planes):
```
Pixel color index = (Plane3_bit << 3) | (Plane2_bit << 2) | (Plane1_bit << 1) | Plane0_bit
```

### 4. 256-Color Paletted (8 bpp, 1 plane)

- 256 colors from extended palette
- One byte per pixel (direct palette index)
- Extended palette stored at end of file
- Extended palette format:
  - Byte 0: 0x0C (palette magic number)
  - Bytes 1-768: 256 RGB triplets (3 bytes per color)

### 5. 24-bit RGB (8 bpp, 3 planes)

- True color without alpha
- Three planes: Red, Green, Blue
- Each plane is 8 bits per pixel
- Planes are organized per scanline:
  ```
  Scanline 0: [R R R ... R] [G G G ... G] [B B B ... B]
  Scanline 1: [R R R ... R] [G G G ... G] [B B B ... B]
  ...
  ```

### 6. 32-bit RGBA (8 bpp, 4 planes)

- True color with alpha channel
- Four planes: Red, Green, Blue, Alpha
- Each plane is 8 bits per pixel
- Organization same as RGB but with additional alpha plane:
  ```
  Scanline 0: [R R R ... R] [G G G ... G] [B B B ... B] [A A A ... A]
  ```

### 7. Grayscale (8 bpp, 1 plane)

- 256 shades of gray
- One byte per pixel (luminance value)
- Indicated by grayscale flag (byte 68 = 2 for pre-PB4)
- Note: This flag is often ignored; many grayscale images use standard paletted encoding

## Color Palettes

PCX supports two types of color palettes:

### EGA Palette (Header Bytes 16-63)

- 16 colors maximum
- 3 bytes per color (RGB)
- Used for 2, 4, 8, and 16-color images
- Located in the header

### Extended Palette (256 colors)

- 256 colors
- Located at end of file after image data
- Format:
  - Identification byte: 0x0C
  - 768 bytes: 256 RGB triplets (R, G, B for each color)
- Used only for 256-color paletted images (8 bpp, 1 plane)

### CGA 16-Color Palette

For reference, the standard CGA 16-color palette values used in PCX:

| Index | Color | RGB Values |
|-------|-------|------------|
| 0 | Black | (0x00, 0x00, 0x00) |
| 1 | Blue | (0x00, 0x00, 0xAA) |
| 2 | Green | (0x00, 0xAA, 0x00) |
| 3 | Cyan | (0x00, 0xAA, 0xAA) |
| 4 | Red | (0xAA, 0x00, 0x00) |
| 5 | Magenta | (0xAA, 0x00, 0xAA) |
| 6 | Brown | (0xAA, 0x55, 0x00) |
| 7 | Light Gray | (0xAA, 0xAA, 0xAA) |
| 8 | Gray | (0x55, 0x55, 0x55) |
| 9 | Light Blue | (0x55, 0x55, 0xFF) |
| 10 | Light Green | (0x55, 0xFF, 0x55) |
| 11 | Light Cyan | (0x55, 0xFF, 0xFF) |
| 12 | Light Red | (0xFF, 0x55, 0x55) |
| 13 | Light Magenta | (0xFF, 0x55, 0xFF) |
| 14 | Yellow | (0xFF, 0xFF, 0x55) |
| 15 | White | (0xFF, 0xFF, 0xFF) |

### CGA 4-Color Palettes

Color 0 always comes from the background index; the other three come from one of 8 standard
CGA 4-color palettes, selected by the (color burst, palette, intensity) bits as a 3-bit index:

| Palette | Burst | Pal | Int | Colors (indices into 16-color palette) |
|---------|-------|-----|-----|---------------------------------------|
| 0 | 0 | 0 | 0 | Green (2), Red (4), Brown (6) |
| 1 | 0 | 0 | 1 | Light Green (10), Light Red (12), Yellow (14) |
| 2 | 0 | 1 | 0 | Cyan (3), Magenta (5), Light Gray (7) |
| 3 | 0 | 1 | 1 | Light Cyan (11), Light Magenta (13), White (15) |
| 4, 6 | 1 | – | 0 | Cyan (3), Red (4), Light Gray (7) |
| 5, 7 | 1 | – | 1 | Light Cyan (11), Light Red (12), White (15) |

With the color burst bit set the palette bit is ignored, so 4/6 and 5/7 are duplicates. Only
palettes 0-3 are reachable through the PC Paintbrush 4.0 encoding.

## BytesPerLine and Padding

- BytesPerLine (header offset 66-67) specifies bytes per scan line per plane
- **Must be an even number** (PCX specification requirement)
- For single-plane images with odd width: one padding byte added per scanline
- For RGB/RGBA: padding applies to each plane independently
- Total bytes per scanline = BytesPerLine × NPlanes

Formula for calculating BytesPerLine:
```
pixels_per_byte = 8 / BitsPerPixel
bytes_needed = (Width + pixels_per_byte - 1) / pixels_per_byte
BytesPerLine = bytes_needed + (bytes_needed & 1)  // Round up to even
```

## Metadata Fields

### DPI (Dots Per Inch)

- HorzDPI (bytes 12-13): Horizontal resolution
- VertDPI (bytes 14-15): Vertical resolution
- Used for print scaling and display purposes
- Common value: 300 DPI for high-quality images

### Screen Size (Paintbrush 4.0+)

- HorzScreenSize (bytes 70-71): Original screen width in pixels
- VertScreenSize (bytes 72-73): Original screen height in pixels
- Indicates the display resolution when image was created
- Common values: 320×200, 640×480, 800×600, etc.

### Paintbrush 4.0 Flag

- Byte 68 (PaletteInfo):
  - 0 = Not a Paintbrush 4.0 file
  - 1 = Paintbrush 4.0 color or grayscale image
  - 2 = Grayscale image (pre-Paintbrush 4.0)
- This flag affects CGA palette interpretation for 320×200 images

## Format Identification

To identify a PCX file and determine its properties:

1. **Check magic byte** (offset 0): Must be 0x0A
2. **Check encoding** (offset 2): Should be 0x01 (RLE)
3. **Read dimensions**: Calculate Width and Height from XMin/XMax, YMin/YMax
4. **Read color parameters**: BitsPerPixel (offset 3) and NPlanes (offset 65)
5. **Determine image type** from BPP and NPlanes combination
6. **For 256-color**: Check for 0x0C byte at end of file for extended palette

## Common Issues and Considerations

### Validation

- BytesPerLine must be even
- BitsPerPixel must be 1, 2, 4, or 8
- NPlanes typically 1, 3, or 4
- BytesPerScanline (BytesPerLine × NPlanes) must be sufficient for image width
- Image dimensions must be positive (Width > 0, Height > 0)

### Version-Specific Behavior

- Grayscale flag interpretation varies by version
- CGA palette encoding differs between Paintbrush 3.0 and 4.0
- Extended palette only in version 5 files
- Screen size fields only valid in Paintbrush 4.0+ files

### Compatibility Notes

- Always encode with RLE (encoding byte = 1)
- Use version 5 for maximum compatibility
- Ensure BytesPerLine is even
- For 256-color images, always include extended palette
- RGB images should use version 5

## References

- Original specification: http://web.archive.org/web/20030111010058/http://www.nist.fss.ru/hr/doc/spec/pcx.htm
- Updated description: https://moddingwiki.shikadi.net/wiki/PCX_Format
- Sample files: http://samples.ffmpeg.org/image-samples/pcx/
