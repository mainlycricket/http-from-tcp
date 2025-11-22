package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/mainlycricket/http-from-tcp/internal/headers"
)

const (
	requestStateInitialized = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	bodyLength  int
	state       int
}

func (r RequestLine) String() string {
	return fmt.Sprintf("- Method: %s\n- Target: %s\n- Version: %s\n", r.Method, r.RequestTarget, r.HttpVersion)
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
	Query         map[string][]string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buffer := make([]byte, 0, 8)
	request := &Request{Headers: headers.Headers{}}

	for request.state != requestStateDone {
		chunk := make([]byte, 8)
		n, err := reader.Read(chunk)
		if err == io.EOF {
			if len(request.Body) < request.bodyLength {
				return nil, errors.New("request body is smaller than Content-Length header value")
			}
			request.state = requestStateDone
			break
		}
		if err != nil {
			return nil, err
		}

		buffer = append(buffer, chunk[:n]...)
		n, err = request.parse(buffer)
		if err != nil {
			return nil, err
		}
		buffer = buffer[n:]
	}

	splits := strings.Split(request.RequestLine.RequestTarget, "?")
	request.RequestLine.RequestTarget = splits[0]
	if len(splits) == 2 {
		request.RequestLine.Query = map[string][]string{}
		for part := range strings.SplitSeq(splits[1], "&") {
			partSplits := strings.Split(part, "=")
			if len(partSplits) == 2 {
				key, value := partSplits[0], partSplits[1]
				existing := request.RequestLine.Query[key]
				existing = append(existing, value)
				request.RequestLine.Query[key] = existing
			}
		}
	}

	return request, nil
}

func (r *Request) parse(data []byte) (int, error) {
	if r.state == requestStateParsingBody {
		if len(r.Body)+len(data) > r.bodyLength {
			return 0, errors.New("request body exceeded Content-Length header value")
		}
		r.Body = append(r.Body, data...)
		if len(r.Body) == r.bodyLength {
			r.state = requestStateDone
		}
		return len(data), nil
	}

	// read until you don't get \r\n
	idx, flag := 0, false
	for idx < len(data)-1 {
		if data[idx] == byte('\r') && data[idx+1] == byte('\n') {
			flag = true
			break
		}
		idx++
	}

	if !flag {
		return 0, nil
	}

	switch r.state {
	case requestStateInitialized:
		{
			requestLine, err := parseRequestLine(data[:idx])
			if err != nil {
				return 0, err
			}
			r.RequestLine = requestLine
			r.state = requestStateParsingHeaders
		}
	case requestStateParsingHeaders:
		{
			_, done, err := r.Headers.Parse(data[:idx+2])
			if err != nil {
				return 0, err
			}
			if len(data[idx+2:]) == 2 && bytes.Equal(data[idx+2:], []byte("\r\n")) {
				done = true
				idx += 2
			}
			if done {
				if bodyLength, ok := r.Headers.Get("Content-Length"); ok {
					parsedBodyLength, err := strconv.Atoi(bodyLength)
					if err != nil {
						return 0, fmt.Errorf(`invalid Content-Length header value: %v`, err)
					}
					if parsedBodyLength > 0 {
						r.Body = make([]byte, 0, parsedBodyLength)
						r.bodyLength = parsedBodyLength
						r.state = requestStateParsingBody
					}
				}
				if r.state != requestStateParsingBody {
					r.state = requestStateDone
				}
			}
		}
	}

	return idx + 2, nil
}

func parseRequestLine(line []byte) (RequestLine, error) {
	parts := bytes.Split(line, []byte(" "))
	if len(parts) != 3 {
		return RequestLine{}, errors.New("not enough parts")
	}

	res := RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(parts[2]),
	}

	if res.Method != strings.ToUpper(res.Method) {
		return RequestLine{}, errors.New("method part is not in capital letters")
	}

	if !strings.HasPrefix(res.RequestTarget, "/") {
		return RequestLine{}, errors.New("invalid target part")
	}

	httpSplit := strings.Split(res.HttpVersion, "/")
	if len(httpSplit) != 2 || httpSplit[0] != "HTTP" || httpSplit[1] != "1.1" {
		return RequestLine{}, errors.New("invalid HTTP part")
	}
	res.HttpVersion = httpSplit[1]

	return res, nil
}
