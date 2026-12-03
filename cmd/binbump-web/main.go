//go:build js && wasm

// Package main provides the WebAssembly in-browser API for binbump.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/bengarrett/binbump"
	"golang.org/x/text/encoding/charmap"
)

var (
	errNoInput = errors.New("input data is required")
	errCharset = errors.New("unknown charset (valid: cp437, cp850, latin1)")
)

//nolint:gochecknoglobals
var (
	version = "devel"
	date    = ""
)

type options struct {
	width   int
	maxRows int
	charset *charmap.Charmap
	debug   bool
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("convert", js.FuncOf(convertPromise))
	api.Set("convertSync", js.FuncOf(convertSync))
	api.Set("version", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if date != "" {
			return fmt.Sprintf("%s (%s)", version, date)
		}

		return version
	}))

	js.Global().Set("binbump", api)

	// Keep runtime active in browser/JS environment
	select {}
}

func convertPromise(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return promiseReject(errNoInput)
	}

	inputVal := args[0]
	var optsVal js.Value
	if len(args) > 1 {
		optsVal = args[1]
	}

	handler := js.FuncOf(func(_ js.Value, pArgs []js.Value) any {
		resolve := pArgs[0]
		reject := pArgs[1]

		go func() {
			input, err := getInputBytes(inputVal)
			if err != nil {
				reject.Invoke(js.Global().Get("Error").New(err.Error()))

				return
			}

			opts, err := parseOptions(optsVal)
			if err != nil {
				reject.Invoke(js.Global().Get("Error").New(err.Error()))

				return
			}

			html, err := render(input, opts)
			if err != nil {
				reject.Invoke(js.Global().Get("Error").New(err.Error()))

				return
			}

			resolve.Invoke(html)
		}()

		return nil
	})

	return js.Global().Get("Promise").New(handler)
}

func convertSync(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		panic(js.Global().Get("Error").New(errNoInput.Error()))
	}

	input, err := getInputBytes(args[0])
	if err != nil {
		panic(js.Global().Get("Error").New(err.Error()))
	}

	var optsVal js.Value
	if len(args) > 1 {
		optsVal = args[1]
	}

	opts, err := parseOptions(optsVal)
	if err != nil {
		panic(js.Global().Get("Error").New(err.Error()))
	}

	html, err := render(input, opts)
	if err != nil {
		panic(js.Global().Get("Error").New(err.Error()))
	}

	return html
}

func render(input []byte, opts options) (string, error) {
	d := binbump.NewDecoder(opts.width, opts.maxRows, binbump.StandardCGA, opts.charset)
	d.Debug = opts.debug
	if err := d.Read(bytes.NewReader(input)); err != nil {
		return "", err
	}

	var sb strings.Builder
	if err := d.Write(&sb); err != nil {
		return "", err
	}

	return sb.String(), nil
}

func getInputBytes(val js.Value) ([]byte, error) {
	if val.IsUndefined() || val.IsNull() {
		return nil, errNoInput
	}

	if val.Type() == js.TypeString {
		return []byte(val.String()), nil
	}

	if val.InstanceOf(js.Global().Get("ArrayBuffer")) {
		val = js.Global().Get("Uint8Array").New(val)
	}

	if val.InstanceOf(js.Global().Get("Uint8Array")) {
		length := val.Get("length").Int()
		dst := make([]byte, length)
		js.CopyBytesToGo(dst, val)

		return dst, nil
	}

	return nil, errors.New("input must be a Uint8Array, ArrayBuffer, or string")
}

func parseOptions(val js.Value) (options, error) {
	opts := options{
		width:   0,
		maxRows: 0,
		charset: charmap.CodePage437,
		debug:   false,
	}

	if val.IsUndefined() || val.IsNull() {
		return opts, nil
	}
	if val.Type() != js.TypeObject {
		return opts, errors.New("options must be an object")
	}

	if v := val.Get("width"); !v.IsUndefined() && !v.IsNull() {
		opts.width = v.Int()
	}
	if v := val.Get("maxRows"); !v.IsUndefined() && !v.IsNull() {
		opts.maxRows = v.Int()
	}
	if v := val.Get("debug"); !v.IsUndefined() && !v.IsNull() {
		opts.debug = v.Bool()
	}
	if v := val.Get("charset"); !v.IsUndefined() && !v.IsNull() {
		switch strings.ToLower(v.String()) {
		case "", "cp437", "437":
			opts.charset = charmap.CodePage437
		case "cp850", "850":
			opts.charset = charmap.CodePage850
		case "latin1", "iso-8859-1", "iso8859-1":
			opts.charset = charmap.ISO8859_1
		default:
			return opts, fmt.Errorf("%w: %q", errCharset, v.String())
		}
	}

	return opts, nil
}

func promiseReject(err error) js.Value {
	return js.Global().Get("Promise").Call("reject", js.Global().Get("Error").New(err.Error()))
}
