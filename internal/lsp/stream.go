package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"unicode/utf8"

	"github.com/sourcegraph/jsonrpc2"
)

type stdio struct {
	io.ReadCloser
	io.Writer
}

// Keep the library's LSP writer. Its reader does not bound headers or payloads.
type codec struct{ jsonrpc2.VSCodeObjectCodec }

func (codec) ReadObject(r *bufio.Reader, v any) error {
	const maxBody = 8 << 20
	length, budget := 0, 8192
	for {
		line, err := r.ReadSlice('\n')
		if err != nil {
			return err
		}
		budget -= len(line)
		if budget < 0 || !bytes.HasSuffix(line, []byte("\r\n")) {
			return errors.New("invalid LSP header")
		}
		if len(line) == 2 {
			break
		}
		key, value, ok := bytes.Cut(line, []byte(":"))
		if !ok {
			return errors.New("malformed LSP header")
		}
		if bytes.EqualFold(key, []byte("Content-Length")) {
			n, err := strconv.Atoi(string(bytes.TrimSpace(value)))
			if err != nil || length != 0 || n <= 0 || n > maxBody {
				return errors.New("invalid Content-Length")
			}
			length = n
		}
	}
	if length == 0 {
		return errors.New("missing Content-Length")
	}
	b := make([]byte, length)
	if _, err := io.ReadFull(r, b); err != nil {
		return err
	}
	// encoding/json silently replaces invalid UTF-8, shifting byte offsets.
	if !utf8.Valid(b) || json.Unmarshal(b, v) != nil {
		return errors.New("invalid JSON-RPC message")
	}
	return nil
}
