package binbump_test

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/bengarrett/binbump"
	"golang.org/x/text/encoding/charmap"
)

// 0x41, 0x00, 0x42, 0x08, 0x63, 0x01, 0x64, 0x09, 0x65, 0x02, 0x66, 0x0A, 0x20, 0x07, 0x20, 0x07,

func ExampleBuffer() {
	data := []byte{0x41, 0x00, 0x42, 0x08}
	const cga = binbump.StandardCGA // cga palette
	const width = 160               // columns
	charset := charmap.CodePage437
	r := bytes.NewReader(data)
	buf, _ := binbump.Buffer(r, width, 0, cga, charset)
	fmt.Printf("%q", buf.String())
	// Output: "<div><span style=\"color:#000;background-color:#000;\">A</span><span style=\"color:#555;background-color:#000;\">B</span>\n</div>"
}

func ExampleBuffer_palette() {
	data := []byte{0x41, 0x00, 0x42, 0x08}
	const cga = binbump.RevisedCGA // revised cga palette
	const width = 160              // columns
	charset := charmap.CodePage437
	r := bytes.NewReader(data)
	buf, _ := binbump.Buffer(r, width, 0, cga, charset)
	fmt.Printf("%q", buf.String())
	// Output: "<div><span style=\"color:#000;background-color:#000;\">A</span><span style=\"color:#4e4e4e;background-color:#000;\">B</span>\n</div>"
}

func ExampleBytes() {
	data := []byte{0x41, 0x00, 0x42, 0x08}
	r := bytes.NewReader(data)
	p, _ := binbump.Bytes(r)
	fmt.Printf("%q", p)
	// Output: "<div><span style=\"color:#000;background-color:#000;\">A</span><span style=\"color:#555;background-color:#000;\">B</span>\n</div>"
}

func ExampleString() {
	data := []byte{0x41, 0x00, 0x42, 0x08}
	r := bytes.NewReader(data)
	s, _ := binbump.String(r)
	fmt.Printf("%q", s)
	// Output: "<div><span style=\"color:#000;background-color:#000;\">A</span><span style=\"color:#555;background-color:#000;\">B</span>\n</div>"
}

func ExampleWriteTo() {
	data := []byte{0x41, 0x00, 0x42, 0x08}
	input := bytes.NewReader(data)
	var b bytes.Buffer
	output := bufio.NewWriter(&b)
	cnt, _ := binbump.WriteTo(input, output)
	output.Flush()
	fmt.Printf("%d bytes written\n%q", cnt, b.String())
	// Output: 124 bytes written
	// "<div><span style=\"color:#000;background-color:#000;\">A</span><span style=\"color:#555;background-color:#000;\">B</span>\n</div>"
}

// Error path tests: ErrReader

func TestBufferNilReader(t *testing.T) {
	t.Parallel()
	buf, err := binbump.Buffer(nil, 160, 0, binbump.StandardCGA, nil)
	if !errors.Is(err, binbump.ErrReader) {
		t.Errorf("expected ErrReader, got %v", err)
	}
	if buf != nil {
		t.Errorf("expected nil buffer, got %v", buf)
	}
}

func TestStringNilReader(t *testing.T) {
	t.Parallel()
	s, err := binbump.String(nil)
	if !errors.Is(err, binbump.ErrReader) {
		t.Errorf("expected ErrReader, got %v", err)
	}
	if s != "" {
		t.Errorf("expected empty string, got %q", s)
	}
}

func TestBytesNilReader(t *testing.T) {
	t.Parallel()
	b, err := binbump.Bytes(nil)
	if !errors.Is(err, binbump.ErrReader) {
		t.Errorf("expected ErrReader, got %v", err)
	}
	if b != nil {
		t.Errorf("expected nil bytes, got %v", b)
	}
}

func TestWriteToNilReader(t *testing.T) {
	t.Parallel()
	var w bytes.Buffer
	n, err := binbump.WriteTo(nil, &w)
	if !errors.Is(err, binbump.ErrReader) {
		t.Errorf("expected ErrReader, got %v", err)
	}
	if n != 0 {
		t.Errorf("expected 0 bytes written, got %d", n)
	}
}

func TestAllColorBits(t *testing.T) {
	t.Parallel()
	// 0xFF has all attribute bits set: fg=15 (White #fff), bg=7 (Gray #aaa)
	data := []byte{0x41, 0xFF}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	expected := "color:#fff;background-color:#aaa;"
	if !strings.Contains(result, expected) {
		t.Errorf("expected %q in output, got %q", expected, result)
	}
}

// Edge case tests: maxRows limit

func TestMaxRows(t *testing.T) {
	t.Parallel()
	// Create data that would fill 3 rows with width=2
	// Each row: 2 chars * 2 bytes per char = 4 bytes per row
	// 3 rows = 12 bytes
	data := []byte{
		0x41, 0x00, 0x42, 0x00, // row 1
		0x43, 0x00, 0x44, 0x00, // row 2
		0x45, 0x00, 0x46, 0x00, // row 3
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 2, 2, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should only have 2 rows plus the wrapper, so 2 newlines inside the div
	rowCount := strings.Count(result, "\n")
	if rowCount != 2 {
		t.Errorf("expected 2 newlines (2 rows), got %d in %q", rowCount, result)
	}
	// Verify it stopped early: A, B, C, D should be present, E and F should not
	for _, ch := range []string{"A", "B", "C", "D"} {
		if !strings.Contains(result, ch) {
			t.Errorf("expected %s in output, got %q", ch, result)
		}
	}
	for _, ch := range []string{"E", "F"} {
		if strings.Contains(result, ch) {
			t.Errorf("unexpected %s in output (should stop at maxRows=2), got %q", ch, result)
		}
	}
}

func TestOddByteCount(t *testing.T) {
	t.Parallel()
	// Provide odd number of bytes (incomplete pair at EOF)
	data := []byte{0x41, 0x00, 0x42} // missing second byte of second pair
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should only contain A (0x41) from first pair, incomplete pair discarded
	if !strings.Contains(result, "A") {
		t.Errorf("expected A in output")
	}
	// B should not be present since its pair was incomplete
	if strings.Contains(result, "B") {
		t.Errorf("unexpected B in output (incomplete pair should be discarded)")
	}
}

func TestPartialRow(t *testing.T) {
	t.Parallel()
	// Data that doesn't align to row boundaries
	data := []byte{
		0x41, 0x00, 0x42, 0x00, 0x43, 0x00, // 3 chars, not aligned to row of 3
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 2, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have 2 rows (first 2 chars, then remaining 1 char on second row)
	rowCount := strings.Count(result, "\n")
	if rowCount != 2 {
		t.Errorf("expected 2 rows, got %d newlines in %q", rowCount, result)
	}
}

// Debug mode tests

func TestDebugMode(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00} // A with black on black
	r := bytes.NewReader(data)
	d := binbump.NewDecoder(160, 0, binbump.StandardCGA, charmap.CodePage437)
	d.Debug = true
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// In debug mode, every character should have a data-xy attribute
	if !strings.Contains(result, "data-xy=") {
		t.Errorf("expected data-xy attribute in debug mode, got %q", result)
	}
	if !strings.Contains(result, "1x1") {
		t.Errorf("expected position 1x1 in debug mode, got %q", result)
	}
}

func TestDebugModeMultipleChars(t *testing.T) {
	t.Parallel()
	data := []byte{
		0x41, 0x00, 0x42, 0x00, // A and B
	}
	r := bytes.NewReader(data)
	d := binbump.NewDecoder(160, 0, binbump.StandardCGA, charmap.CodePage437)
	d.Debug = true
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Check for both positions
	if !strings.Contains(result, "1x1") || !strings.Contains(result, "1x2") {
		t.Errorf("expected positions 1x1 and 1x2 in debug mode, got %q", result)
	}
}

// Color methods tests

func TestColorFGEmpty(t *testing.T) {
	t.Parallel()
	c := binbump.Color("")
	result := c.FG()
	if result != "" {
		t.Errorf("expected empty string for empty color FG(), got %q", result)
	}
}

func TestColorFG(t *testing.T) {
	t.Parallel()
	c := binbump.Black
	result := c.FG()
	expected := "color:#000;"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestColorBGEmpty(t *testing.T) {
	t.Parallel()
	c := binbump.Color("")
	result := c.BG()
	if result != "" {
		t.Errorf("expected empty string for empty color BG(), got %q", result)
	}
}

func TestColorBG(t *testing.T) {
	t.Parallel()
	c := binbump.Black
	result := c.BG()
	expected := "background-color:#000;"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestColorBGLongHex(t *testing.T) {
	t.Parallel()
	c := binbump.BlueR
	result := c.BG()
	expected := "background-color:#0000c4;"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// NewDecoder tests

func TestDefaultWidth(t *testing.T) {
	t.Parallel()
	d := binbump.NewDecoder(0, 0, binbump.StandardCGA, nil)
	if d == nil {
		t.Fatalf("expected decoder, got nil")
	}
	// Width should default to 160. We can infer this from the columns field
	// by processing data and checking row boundaries
	data := make([]byte, 0, 640)
	for range 320 { // 320 bytes = 160 characters
		data = append(data, 0x41, 0x00) // add A with black on black
	}
	r := bytes.NewReader(data)
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// After 160 characters, we should be at row 2, column 1
	// We can verify by checking buffer length (should be 2 rows)
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Count newlines to verify rows
	rowCount := strings.Count(result, "\n")
	if rowCount != 2 {
		t.Errorf("expected 2 rows for 320 chars with width 160, got %d newlines", rowCount)
	}
}

func TestNegativeWidth(t *testing.T) {
	t.Parallel()
	d := binbump.NewDecoder(-5, 0, binbump.StandardCGA, nil)
	if d == nil {
		t.Fatalf("expected decoder, got nil")
	}
	// Negative width should also default to 160
	data := make([]byte, 0, 320)
	for range 160 {
		data = append(data, 0x41, 0x00)
	}
	r := bytes.NewReader(data)
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have exactly 1 row for 160 chars with width 160
	rowCount := strings.Count(result, "\n")
	if rowCount != 1 {
		t.Errorf("expected 1 row, got %d newlines", rowCount)
	}
}

func TestWidthOne(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00, 0x42, 0x00}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 1, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	want := "<div><span style=\"color:#000;background-color:#000;\">A</span>\n<span style=\"color:#000;background-color:#000;\">B</span>\n</div>"
	if result != want {
		t.Errorf("got %q, want %q", result, want)
	}
}

func TestCustomWidth(t *testing.T) {
	t.Parallel()
	d := binbump.NewDecoder(10, 0, binbump.StandardCGA, nil)
	if d == nil {
		t.Fatalf("expected decoder, got nil")
	}
	// Create data for 30 characters (3 rows of 10)
	data := make([]byte, 0, 60)
	for range 30 {
		data = append(data, 0x41, 0x00)
	}
	r := bytes.NewReader(data)
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have 3 rows
	rowCount := strings.Count(result, "\n")
	if rowCount != 3 {
		t.Errorf("expected 3 rows, got %d newlines", rowCount)
	}
}

func TestStandardCGA(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00, 0x42, 0x08}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// StandardCGA should have color #555 for intense black
	if !strings.Contains(result, "color:#555") {
		t.Errorf("expected StandardCGA color #555, got %q", result)
	}
}

func TestRevisedCGA(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00, 0x42, 0x08}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.RevisedCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// RevisedCGA should have color #4e4e4e for intense black
	if !strings.Contains(result, "color:#4e4e4e") {
		t.Errorf("expected RevisedCGA color #4e4e4e, got %q", result)
	}
}

func TestCustomCharset(t *testing.T) {
	t.Parallel()
	cs := charmap.CodePage850
	data := []byte{0x9B, 0x00} // 'ø' in CP850 (vs '¢' in CP437)
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	if !strings.Contains(result, "ø") {
		t.Errorf("expected ø (CP850 0x9B) in output, got %q", result)
	}
}

func TestNilCharset(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00} // 'A'
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	if !strings.Contains(result, "A") {
		t.Errorf("expected A in output with default charset, got %q", result)
	}
}

// Row wrapping and line joining tests

func TestRowWrap(t *testing.T) {
	t.Parallel()
	// Create data exactly at column boundary
	data := []byte{0x41, 0x00, 0x42, 0x00} // 2 chars, width 2
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 2, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have exactly 1 row (2 chars fit exactly in width 2)
	rowCount := strings.Count(result, "\n")
	if rowCount != 1 {
		t.Errorf("expected 1 row, got %d newlines", rowCount)
	}
	if !strings.Contains(result, "A") || !strings.Contains(result, "B") {
		t.Errorf("expected both A and B in output")
	}
}

func TestMultipleRows(t *testing.T) {
	t.Parallel()
	// Create multiple rows
	data := []byte{
		0x41, 0x00, 0x42, 0x00, // row 1: A, B (width 2)
		0x43, 0x00, 0x44, 0x00, // row 2: C, D (width 2)
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 2, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have 2 rows
	rowCount := strings.Count(result, "\n")
	if rowCount != 2 {
		t.Errorf("expected 2 rows, got %d newlines", rowCount)
	}
	// All characters should be present
	if !strings.Contains(result, "A") || !strings.Contains(result, "B") ||
		!strings.Contains(result, "C") || !strings.Contains(result, "D") {
		t.Errorf("expected all characters A, B, C, D in output")
	}
}

// Color span optimization test

func TestMergeSameColor(t *testing.T) {
	t.Parallel()
	// Characters with same color attributes should share a span
	data := []byte{
		0x41, 0x00, // A with black on black
		0x42, 0x00, // B with black on black (same as A)
		0x43, 0x01, // C with blue on black (different)
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// A and B should be in the same span
	// Count the number of </span> tags - with optimization should be fewer
	spanCloseCount := strings.Count(result, "</span>")
	if spanCloseCount < 1 {
		t.Errorf("expected at least 1 closing span tag, got %d", spanCloseCount)
	}
	// C should be in a separate span due to different colors
	if !strings.Contains(result, "AB") || !strings.Contains(result, "C") {
		t.Errorf("expected A and B together, and C separate, got %q", result)
	}
}

func TestSplitDifferentColors(t *testing.T) {
	t.Parallel()
	// Characters with different color attributes should have separate spans
	data := []byte{
		0x41, 0x00, // A with black on black
		0x42, 0x08, // B with intense black on black (different)
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should have separate spans
	if !strings.Contains(result, "</span><span") {
		t.Errorf("expected separate spans for different colors, got %q", result)
	}
}

// Edge case: empty input

func TestEmptyInput(t *testing.T) {
	t.Parallel()
	data := []byte{} // empty
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should be a valid (empty) div
	if !strings.Contains(result, "<div>") || !strings.Contains(result, "</div>") {
		t.Errorf("expected valid empty div, got %q", result)
	}
}

// Edge case: single character

func TestSingleChar(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00} // A with black on black
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	if !strings.Contains(result, "A") {
		t.Errorf("expected A in output, got %q", result)
	}
	// Should have proper span structure
	if !strings.Contains(result, "<span") || !strings.Contains(result, "</span>") {
		t.Errorf("expected proper span structure, got %q", result)
	}
}

// WriteChar continuation on same color attribute

func TestContinueSpan(t *testing.T) {
	t.Parallel()
	// Test internal behavior: consecutive chars with same attribute continue in same span
	data := []byte{
		0x41, 0x05, // A with magenta on black
		0x42, 0x05, // B with magenta on black (same attribute)
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// A and B should be together without a closing and reopening span
	if !strings.Contains(result, "AB") {
		t.Errorf("expected A and B together in same span, got %q", result)
	}
}

// HTML escaping test

func TestRealBinFile(t *testing.T) {
	t.Parallel()
	f, err := os.Open("testdata/test1.bin")
	if err != nil {
		t.Fatalf("open test1.bin: %v", err)
	}
	defer func() { _ = f.Close() }()

	got, err := binbump.String(f)
	if err != nil {
		t.Fatalf("decode test1.bin: %v", err)
	}
	if strings.ContainsRune(got, '\x00') {
		t.Errorf("output contains NUL byte")
	}
	if strings.Contains(got, "SAUCE") || strings.Contains(got, "Anonymous") {
		t.Errorf("output contains leaked SAUCE metadata")
	}
	// test1.bin is 80x25 (from SAUCE BinaryText FileType=40 -> 80 cols)
	if rows := strings.Count(got, "\n"); rows != 25 {
		t.Errorf("expected 25 rows, got %d", rows)
	}
	// Row 2 should contain the colored text "THIS IS A Φ TEST Φ"
	lines := strings.Split(strings.TrimPrefix(got, "<div>"), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}
	for _, want := range []string{"THIS IS A ", "Φ ", "TEST ", "Φ"} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("expected %q on row 2, got %q", want, lines[1])
		}
	}
}

func TestDefacto2Logo(t *testing.T) {
	t.Parallel()
	f, err := os.Open("testdata/defacto2.bin")
	if err != nil {
		t.Fatalf("open defacto2.bin: %v", err)
	}
	defer func() { _ = f.Close() }()

	buf, err := binbump.Buffer(f, 0, 0, binbump.StandardCGA, charmap.CodePage850)
	if err != nil {
		t.Fatalf("decode defacto2.bin: %v", err)
	}
	got := buf.String()
	if strings.ContainsRune(got, '\x00') {
		t.Errorf("output contains NUL byte")
	}
	if strings.Contains(got, "SAUCE") {
		t.Errorf("output contains leaked SAUCE metadata")
	}
	if rows := strings.Count(got, "\n"); rows != 7 {
		t.Errorf("expected 7 rows, got %d", rows)
	}
	for _, want := range []string{"defacto2.net", "color:#ff5;", "color:#5ff;", "█", "▓", "▒"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output", want)
		}
	}
}

func TestControlBytes(t *testing.T) {
	t.Parallel()
	data := []byte{
		0x00, 0x07, // NUL -> space
		0x01, 0x07, // ☺
		0x03, 0x07, // ♥
		0x7F, 0x07, // ⌂
	}
	got, err := binbump.String(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "<div><span style=\"color:#aaa;background-color:#000;\"> ☺♥⌂</span>\n</div>"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHTMLEscape(t *testing.T) {
	t.Parallel()
	// Character that needs HTML escaping (none in CodePage437 directly, but test the flow)
	// 0x3C is '<', 0x3E is '>', 0x26 is '&', 0x22 is '"'
	data := []byte{0x3C, 0x00} // '<' character
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	// Should be escaped as &lt;
	if !strings.Contains(result, "&lt;") {
		t.Errorf("expected escaped &lt;, got %q", result)
	}
}

// Decoder Write method tests

func TestWrite(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00}
	r := bytes.NewReader(data)
	d := binbump.NewDecoder(160, 0, binbump.StandardCGA, nil)
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	err = d.Write(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	if !strings.Contains(result, "<div>") || !strings.Contains(result, "</div>") {
		t.Errorf("expected div wrapper, got %q", result)
	}
}

func TestWriteNil(t *testing.T) {
	t.Parallel()
	// Write should handle nil writer gracefully (writes to io.Discard)
	data := []byte{0x41, 0x00}
	r := bytes.NewReader(data)
	d := binbump.NewDecoder(160, 0, binbump.StandardCGA, nil)
	err := d.Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err = d.Write(nil)
	if err != nil {
		t.Fatalf("unexpected error with nil writer: %v", err)
	}
}

// Test with buffer.WriteTo

func TestWriteTo(t *testing.T) {
	t.Parallel()
	data := []byte{0x41, 0x00, 0x42, 0x08}
	r := bytes.NewReader(data)
	var dest bytes.Buffer
	n, err := binbump.WriteTo(r, &dest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n <= 0 {
		t.Errorf("expected positive bytes written, got %d", n)
	}
	result := dest.String()
	if !strings.Contains(result, "A") || !strings.Contains(result, "B") {
		t.Errorf("expected A and B in output, got %q", result)
	}
}

// Test row count accuracy

func TestRowCount(t *testing.T) {
	t.Parallel()
	// Create exactly 2 rows with width 3
	data := []byte{
		0x41, 0x00, 0x42, 0x00, 0x43, 0x00, // row 1: A, B, C
		0x44, 0x00, 0x45, 0x00, 0x46, 0x00, // row 2: D, E, F
	}
	r := bytes.NewReader(data)
	buf, err := binbump.Buffer(r, 3, 0, binbump.StandardCGA, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := buf.String()
	lines := strings.Split(result, "\n")
	// Filter out empty lines (there will be one after final newline inside div)
	nonEmptyLines := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			nonEmptyLines++
		}
	}
	if nonEmptyLines < 2 {
		t.Errorf("expected at least 2 non-empty lines, got %d", nonEmptyLines)
	}
}

// Benchmark tests

// generateTestData creates realistic screen dump data with alternating bytes
// and varying attributes to simulate typical screen content with mixed colors.
func generateTestData(byteCount int) []byte {
	data := make([]byte, byteCount)
	for i := 0; i < byteCount; i += 2 {
		// Alternate characters for variety
		char := byte((i / 2) % 26)
		data[i] = 0x41 + char // A-Z
		// Cycle through different attributes to simulate varied colors
		data[i+1] = byte((i / 2) % 16)
	}
	return data
}

// BenchmarkBuffer_Small measures Buffer() performance with small input (80x1).
func BenchmarkBufferSmall(b *testing.B) {
	// Small screen: 80 columns x 1 row = 160 bytes
	data := generateTestData(160)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		_, err := binbump.Buffer(r, 80, 0, binbump.StandardCGA, nil)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkBuffer_Medium measures Buffer() performance with typical screen (80x25).
func BenchmarkBufferMedium(b *testing.B) {
	// Typical screen: 80 columns x 25 rows = 4000 bytes
	data := generateTestData(4000)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		_, err := binbump.Buffer(r, 80, 0, binbump.StandardCGA, nil)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkBuffer_Large measures Buffer() performance with large input (160x50).
func BenchmarkBufferLarge(b *testing.B) {
	// Large screen: 160 columns x 50 rows = 16000 bytes
	data := generateTestData(16000)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		_, err := binbump.Buffer(r, 160, 0, binbump.StandardCGA, nil)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkString_Typical measures String() performance with typical data.
func BenchmarkString(b *testing.B) {
	// Typical size: 4000 bytes
	data := generateTestData(4000)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		_, err := binbump.String(r)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkBytes_Typical measures Bytes() performance with typical data.
func BenchmarkBytes(b *testing.B) {
	// Typical size: 4000 bytes
	data := generateTestData(4000)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		_, err := binbump.Bytes(r)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkWriteTo_Typical measures WriteTo() performance with typical data.
func BenchmarkWriteTo(b *testing.B) {
	// Typical size: 4000 bytes
	data := generateTestData(4000)
	b.ReportAllocs()
	for b.Loop() {
		r := bytes.NewReader(data)
		var w bytes.Buffer
		_, err := binbump.WriteTo(r, &w)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkDecoder_Read_Typical measures Decoder.Read() performance with typical data.
func BenchmarkRead(b *testing.B) {
	// Typical size: 4000 bytes
	data := generateTestData(4000)
	b.ReportAllocs()
	for b.Loop() {
		d := binbump.NewDecoder(80, 0, binbump.StandardCGA, nil)
		r := bytes.NewReader(data)
		err := d.Read(r)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

// BenchmarkDecoder_Write_Typical measures Decoder.Write() template performance.
func BenchmarkWrite(b *testing.B) {
	// Typical size: 4000 bytes
	data := generateTestData(4000)
	d := binbump.NewDecoder(80, 0, binbump.StandardCGA, nil)
	r := bytes.NewReader(data)
	err := d.Read(r)
	if err != nil {
		b.Fatalf("unexpected error: %v", err)
	}

	b.ReportAllocs()
	for b.Loop() {
		var w bytes.Buffer
		err := d.Write(&w)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}
