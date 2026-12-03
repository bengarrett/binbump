// Package binbump converts binary screen dumps of the IBM PC graphic and BIOS
// text mode characters, and CGA, EGA, and VGA colors into an HTML representation.
package binbump

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var (
	ErrAttribute = errors.New("binbump: attribute is not a 4-bit color value")
	ErrReader    = errors.New("binbump: reader is nil")
)

// Palette sets the 4-bit (0-15) color codes to a colorset of RGB values.
type Palette uint

const (
	// StandardCGA is the Color Graphics Adapter colorset defined by IBM for the PC in 1981.
	StandardCGA Palette = iota
	// RevisedCGA is the Revised Color Graphics colorset as documented by VilaR,
	// https://int10h.org/blog/2022/06/ibm-5153-color-true-cga-palette/
	RevisedCGA
)

// Color code represented as a hexadecimal triplet or six-digit value.
type Color string

const (
	Black    Color = "000" // 00 black
	Blue     Color = "00a" // 01 blue
	Green    Color = "0a0" // 02 green
	Cyan     Color = "0aa" // 03 cyan
	Red      Color = "a00" // 04 red
	Magenta  Color = "a0a" // 05 magenta
	Brown    Color = "a50" // 06 brown
	Gray     Color = "aaa" // 07 gray
	BlackI   Color = "555" // 08 intense black
	BlueI    Color = "55f" // 09 intense blue
	GreenI   Color = "5f5" // 10 intense green
	CyanI    Color = "5ff" // 11 intense cyan
	RedI     Color = "f55" // 12 intense red
	MagentaI Color = "f5f" // 13 intense magenta
	Yellow   Color = "ff5" // 14 intense brown (yellow)
	White    Color = "fff" // 15 intense gray (white)

	BlueR     Color = "0000c4" // 01 blue
	GreenR    Color = "00c400" // 02 green
	CyanR     Color = "00c4c4" // 03 cyan
	RedR      Color = "c40000" // 04 red
	MagentaR  Color = "c400c4" // 05 magenta
	BrownR    Color = "c47e00" // 06 brown
	GrayR     Color = "c4c4c4" // 07 gray
	BlackIR   Color = "4e4e4e" // 08 intense black
	BlueIR    Color = "4e4edc" // 09 intense blue
	GreenIR   Color = "4edc4e" // 10 intense green
	CyanIR    Color = "4ef3f3" // 11 intense cyan
	RedIR     Color = "dc4e4e" // 12 intense red
	MagentaIR Color = "f34ef3" // 13 intense magenta
	YellowR   Color = "f3f34e" // 14 intense brown (yellow)
)

// BG returns the CSS background-color property and color value.
func (c Color) BG() string {
	if c == "" {
		return ""
	}
	return "background-color:#" + string(c) + ";"
}

// FG returns the CSS color property and color value.
func (c Color) FG() string {
	if c == "" {
		return ""
	}
	return "color:#" + string(c) + ";"
}

type Colors [16]Color

func CGA() Colors {
	return Colors{
		Black, Blue, Green, Cyan, Red, Magenta, Brown, Gray,
		BlackI, BlueI, GreenI, CyanI, RedI, MagentaI, Yellow, White,
	}
}

func CGARevised() Colors {
	return Colors{
		Black, BlueR, GreenR, CyanR, RedR, MagentaR, BrownR, GrayR,
		BlackIR, BlueIR, GreenIR, CyanIR, RedIR, MagentaIR, YellowR, White,
	}
}

// Decoder maintains the screen buffer and print character state.
type Decoder struct {
	Debug       bool // Debug will wrap every character in its own <span> element with a data-xy attribute.
	charset     *charmap.Charmap
	colors      Colors
	columns     int // maximum
	customWidth bool
	column      int
	row         int
	maxRows     int
	buffer      []string
	currentAttr byte
	fgStyles    [16]string // Pre-cached FG CSS strings
	bgStyles    [16]string // Pre-cached BG CSS strings
	lineBuilder *strings.Builder
}

// NewDecoder creates a Decoder with a given width (columns). If width <= 0, 160 is used
// (or the width from a SAUCE BinaryText record if present).
// maxRows should usually be left at 0, its use is only intended for screen dumps that
// contain trailing NULL or corrupt SAUCE metadata that should be ignored.
//
// Palette can either be [StandardCGA] or [RevisedCGA].
//
// Generally the charset of a binary screen dump is [charmap.CodePage437],
// which is used by default when a nil value is used.
func NewDecoder(width, maxRows int, pal Palette, charset *charmap.Charmap) *Decoder {
	customWidth := width > 0
	if width <= 0 {
		width = 160
	}
	if charset == nil {
		charset = charmap.CodePage437
	}

	d := &Decoder{ //nolint:exhaustruct_v5
		charset:     charset,
		columns:     width,
		customWidth: customWidth,
		column:      1,
		row:         1,
		maxRows:     0,
		lineBuilder: &strings.Builder{},
	}

	// Pre-allocate buffer for typical screen sizes (25-30 rows)
	bufferCapacity := 25
	if maxRows > 0 {
		d.maxRows = maxRows
		bufferCapacity = maxRows
	}
	d.buffer = make([]string, 0, bufferCapacity)

	switch pal { //nolint:exhaustive
	case RevisedCGA:
		d.colors = CGARevised()
	default:
		d.colors = CGA()
	}

	// Pre-cache CSS style strings
	for i := range 16 {
		d.fgStyles[i] = d.colors[i].FG()
		d.bgStyles[i] = d.colors[i].BG()
	}

	return d
}

// Buffer creates a new Buffer containing the HTML elements of the binary dump
// found in the Reader.
//
// The other arguments are used by the [NewDecoder] which documents their purpose.
func Buffer(r io.Reader, width, maxRows int, pal Palette, charset *charmap.Charmap) (*bytes.Buffer, error) {
	if r == nil {
		return nil, ErrReader
	}

	d := NewDecoder(width, maxRows, pal, charset)
	if err := d.Read(r); err != nil {
		return nil, err
	}

	wr := new(bytes.Buffer)
	if err := d.Write(wr); err != nil {
		return nil, err
	}

	return wr, nil
}

// Bytes returns the HTML elements of the binary dump found in the Reader.
// It assumes the Reader is using IBM Code Page 437 encoding.
func Bytes(r io.Reader) ([]byte, error) {
	buf, err := Buffer(r, 0, 0, StandardCGA, nil)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// String returns the HTML elements of the binary dump found in the Reader.
// It assumes the Reader is using IBM Code Page 437 encoding.
func String(r io.Reader) (string, error) {
	buf, err := Buffer(r, 0, 0, StandardCGA, nil)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

// WriteTo writes to w the HTML elements of the binary dump found in the Reader.
// It assumes the Reader is using IBM Code Page 437 encoding.
//
// The return int64 is the number of bytes written.
func WriteTo(r io.Reader, w io.Writer) (int64, error) {
	const format = "buffer write to: %w"

	buf, err := Buffer(r, 0, 0, StandardCGA, nil)
	if err != nil {
		return 0, err
	}

	n, err := buf.WriteTo(w)
	if err != nil {
		return 0, fmt.Errorf(format, err)
	}
	return n, nil
}

// Write writes to w the full HTML fragment with outer div and inner lines joined with newlines.
func (d *Decoder) Write(wr io.Writer) error {
	const format = "decoder write: %w"
	if wr == nil {
		wr = io.Discard
	}
	if _, err := io.WriteString(wr, "<div>"); err != nil {
		return fmt.Errorf(format, err)
	}
	for _, s := range d.buffer {
		if _, err := io.WriteString(wr, s); err != nil {
			return fmt.Errorf(format, err)
		}
	}
	if _, err := io.WriteString(wr, "</div>"); err != nil {
		return fmt.Errorf(format, err)
	}
	return nil
}

// trimSAUCE strips a trailing SAUCE metadata record (plus optional COMNT block and 0x1A EOF byte).
// For BinaryText records (DataType == 5), it also returns the encoded column width (FileType * 2).
func trimSAUCE(data []byte) ([]byte, int) {
	const (
		sauceID         = "SAUCE00"
		comntID         = "COMNT"
		sauceLen        = 128
		comntLineLen    = 64
		dataTypeOff     = 94
		fileTypeOff     = 95
		commentsOff     = 104
		binaryText      = 5
		widthMultiplier = 2
		eofByte         = 0x1A
	)
	if len(data) < sauceLen || string(data[len(data)-sauceLen:len(data)-sauceLen+len(sauceID)]) != sauceID {
		return data, 0
	}

	rec := data[len(data)-sauceLen:]
	end := len(data) - sauceLen

	if comments := int(rec[commentsOff]); comments > 0 {
		blockLen := len(comntID) + comments*comntLineLen
		if end >= blockLen && string(data[end-blockLen:end-blockLen+len(comntID)]) == comntID {
			end -= blockLen
		}
	}
	if end > 0 && data[end-1] == eofByte {
		end--
	}

	width := 0
	if rec[dataTypeOff] == binaryText && rec[fileTypeOff] > 0 {
		width = int(rec[fileTypeOff]) * widthMultiplier
	}
	return data[:end], width
}

// Read reads each pair of bytes from r and interprets the color sequences, updating the buffer.
func (d *Decoder) Read(r io.Reader) error { //nolint:cyclop
	const (
		format   = "decoder read: %w"
		pairSize = 2
	)
	if r == nil {
		return ErrReader
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf(format, err)
	}

	data, sauceWidth := trimSAUCE(data)
	if !d.customWidth && sauceWidth > 0 {
		d.columns = sauceWidth
	}

	for i := 0; i+1 < len(data); i += pairSize {
		chr := data[i]
		atr := data[i+1]
		if err := d.writeChar(chr, atr); err != nil {
			return err
		}

		if d.endOfRow() {
			d.writeRow()
			if d.maxRows > 0 && d.row > d.maxRows {
				break
			}
			continue
		}

		d.column++
	}
	if d.column != 1 {
		d.writeRow()
	}

	return nil
}

// decodeAttr returns the foreground and background
// colors that are an int between 0 and 15.
func decodeAttr(b byte) (uint8, uint8) {
	const colors = 0x07
	const intensity = 0x01
	const shiftInt = 3
	const shiftCol = 4

	fgLow := b & colors                  // bits 0-2
	fgInt := (b >> shiftInt) & intensity // bit 3
	bg := (b >> shiftCol) & colors       // bits 4-6
	fg := fgLow | (fgInt << shiftInt)    // 0..15

	return fg, bg
}

func (d *Decoder) endOfRow() bool {
	return d.column >= d.columns
}

// cp437Controls maps IBM PC video memory bytes 0x00-0x1F to their CP437 display glyphs.
// 0x00 renders as a space in video memory rather than a NUL byte.
//
//nolint:gochecknoglobals
var cp437Controls = [32]rune{
	' ', '☺', '☻', '♥', '♦', '♣', '♠', '•',
	'◘', '○', '◙', '♂', '♀', '♪', '♫', '☼',
	'►', '◄', '↕', '‼', '¶', '§', '▬', '↨',
	'↑', '↓', '→', '←', '∟', '↔', '▲', '▼',
}

func (d *Decoder) decodeChar(b byte) rune {
	const (
		nulByte   = 0x00
		spaceByte = 0x20
		delByte   = 0x7F
	)
	if b == nulByte {
		return ' '
	}
	if d.charset == charmap.CodePage437 {
		if b < spaceByte {
			return cp437Controls[b]
		}
		if b == delByte {
			return '⌂'
		}
	}
	return d.charset.DecodeByte(b)
}

func (d *Decoder) writeChar(b, atr byte) error {
	const format = "data is not a video binary dump %X %s color, %d > 15: %w"
	const lastColor = 15

	fg, bg := decodeAttr(atr)

	// Safety check (assumes fg/bg are unsigned integers so they can't be negative)
	if fg > lastColor {
		return fmt.Errorf(format, fg, "foreground", fg, ErrAttribute)
	}
	if bg > lastColor {
		return fmt.Errorf(format, bg, "background", bg, ErrAttribute)
	}

	chr := html.EscapeString(string(d.decodeChar(b)))
	fgc := d.fgStyles[fg]
	bgc := d.bgStyles[bg]

	if d.Debug {
		// debug wraps every character within its own span element
		d.lineBuilder.WriteString(`<span data-xy="`)
		d.lineBuilder.WriteString(strconv.Itoa(d.row))
		d.lineBuilder.WriteString(`x`)
		d.lineBuilder.WriteString(strconv.Itoa(d.column))
		d.lineBuilder.WriteString(`" style="`)
		d.lineBuilder.WriteString(fgc)
		d.lineBuilder.WriteString(bgc)
		d.lineBuilder.WriteString(`">`)
		d.lineBuilder.WriteString(chr)
		d.lineBuilder.WriteString(`</span>`)
		return nil
	}

	// If the color attributes are identical to the previous character,
	// append the character to the current span.
	if d.column > 1 && d.currentAttr == atr {
		d.lineBuilder.WriteString(chr)
		return nil
	}

	// Start of a new row: open the first span
	if d.column <= 1 {
		d.lineBuilder.WriteString(`<span style="`)
		d.lineBuilder.WriteString(fgc)
		d.lineBuilder.WriteString(bgc)
		d.lineBuilder.WriteString(`">`)
		d.lineBuilder.WriteString(chr)
		d.currentAttr = atr
		return nil
	}

	// Colors have changed mid-row: close the previous span and open a new one
	d.lineBuilder.WriteString(`</span><span style="`)
	d.lineBuilder.WriteString(fgc)
	d.lineBuilder.WriteString(bgc)
	d.lineBuilder.WriteString(`">`)
	d.lineBuilder.WriteString(chr)
	d.currentAttr = atr

	return nil
}

func (d *Decoder) writeRow() {
	if !d.Debug && d.lineBuilder.Len() > 0 {
		d.lineBuilder.WriteString(`</span>`)
	}
	d.lineBuilder.WriteString("\n")
	d.buffer = append(d.buffer, d.lineBuilder.String())
	d.lineBuilder.Reset()
	d.row++
	d.column = 1
}
