package headers

import (
	"bytes"
	"fmt"
)

type Headers map[string]string

var CLRF = []byte("\r\n")

func NewHeaders() Headers {
	return map[string]string{}
}

func parseHeader(fieldline []byte) (string, string, error) {
	parts := bytes.SplitN(fieldline, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed field-line")
	}

	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(name, []byte(" ")) {
		return "", "", fmt.Errorf("malformed field-name")
	}

	return string(name), string(value), nil

}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data, CLRF)
		if idx == -1 {
			break
		}

		// EMPTY HEADER
		if idx == 0 {
			done = true
			break
		}

		name, value, err := parseHeader(data[:idx])
		if err != nil {
			return 0, false, err
		}

		read += idx + len(CLRF)
		h[name] = value
	}
	return read, done, nil
}
