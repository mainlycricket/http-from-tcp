package headers

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

type Headers map[string]string

func (h Headers) String() string {
	var res string

	for key, value := range h {
		res += fmt.Sprintf("- %s: %s\n", key, value)
	}

	return res
}

func (h Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	value, ok := h[key]
	return value, ok
}

const CRLF = "\r\n"

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	if bytes.HasPrefix(data, []byte(CRLF)) {
		return 2, true, nil
	}

	var bytesN int

	for line := range bytes.SplitSeq(data, []byte(CRLF)) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		bytesN += len(line) + 2

		parts := bytes.SplitN(line, []byte(":"), 2)
		if len(parts) != 2 {
			return 0, false, fmt.Errorf(`invalid line header line %d`, len(h)+1)
		}

		key := strings.ToLower(string(parts[0]))
		value := strings.TrimSpace(string(parts[1]))

		if key != strings.TrimSpace(key) {
			return 0, false, fmt.Errorf(`invalid line header key %d`, len(h)+1)
		}

		for _, ch := range key {
			if ch >= 'a' && ch <= 'z' {
				continue
			}
			if ch >= '0' && ch <= '9' {
				continue
			}
			if !slices.Contains([]rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}, ch) {
				return 0, false, fmt.Errorf(`invalid line header key %d`, len(h)+1)
			}
		}

		if existingValue, ok := h[key]; ok {
			h[key] = fmt.Sprintf(`%s,%v`, existingValue, value)
		} else {
			h[key] = value
		}
	}

	return bytesN, false, nil
}
