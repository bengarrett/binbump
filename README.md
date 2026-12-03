# BINbump

[![Go Reference](https://pkg.go.dev/badge/github.com/bengarrett/binbump.svg)](https://pkg.go.dev/github.com/bengarrett/binbump)

BINbump converts binary screen dumps of the IBM PC graphic and BIOS text mode characters, and CGA, EGA, and VGA colors
into an HTML fragment for use in a template or webpage.

See the [reference documentation](https://pkg.go.dev/github.com/bengarrett/binbump) for usage and examples, including changing the character sets and the color palette.

BINbump was created for and is in use on the website archive Defacto2, home to [thousands of ANSI and binary](https://defacto2.net/search/file?query=.bin) texts and artworks that are now rendered in HTML.

Try [BINbump](https://bengarrett.github.io/binbump/) in your browser.

## Terminal Utility

A small, standalone program is provided for converting files without the need for writing Go code.

### [Download the latest release](https://github.com/bengarrett/binbump/releases/latest)

```bash
# Or, install with Go
go install github.com/bengarrett/binbump/cmd/binbump@latest

# Or, build the binary
cd binbump
go build ./cmd/binbump

# Convert a BIN file to a standalone HTML page
./binbump screen.bin

# Embed the IBM VGA 8x16 font into the HTML page
./binbump -embed-font screen.bin preview.html

# Convert with custom width, charset, and output only the <div> fragment
./binbump -width 80 -charset cp850 -fragment screen.bin out.html
```

## Quick usage

```sh
go get github.com/bengarrett/binbump
```

```go
package main

import (
	"log"
	"os"

	"github.com/bengarrett/binbump"
)

func main() {
	file, err := os.Open("file.bin")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	if _, err := binbump.WriteTo(file, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
```

## Huh, example?

In a `.bin` binary art file, each character is a 2-byte `[character, attribute]` pair. In this hexadecimal example, `HI` is yellow on blue, followed by `!` using white on blue:

```text
48 1E  49 1E  21 1F
```

Produces:

```html
<div><span style="color:#ff5;background-color:#00a;">HI</span><span style="color:#fff;background-color:#00a;">!</span>
</div>
```

## Not supported

- XBIN, which is an incompatible format.

## SAUCE metadata

BINbump will read the column width value but otherwise it strips trailing SAUCE records. For full SAUCE parsing, use [bengarrett/sauce](https://github.com/bengarrett/sauce).

## Similar projects

- [Deark](https://github.com/jsummers/deark) is a utility that can output BIN to HTML or an image.
- [Ansilove](https://github.com/ansilove) is a collection of tools to convert BIN to images.
- [Ultimate Oldschool PC Font Pack](https://int10h.org/oldschool-pc-fonts/) offers various retro DOS and PC fonts.
