package response

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"strconv"

	"github.com/mainlycricket/http-from-tcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusInternalServerError StatusCode = 500
)

type Writer struct {
	w io.WriteCloser
}

func NewWriter(w io.WriteCloser) *Writer {
	return &Writer{w: w}
}

func (w *Writer) WriteResponse(statusCode StatusCode, headers headers.Headers, body []byte) error {
	if err := w.WriteStatusLine(statusCode); err != nil {
		log.Println("failed to write status code")
		return err
	}

	if err := w.WriteHeaders(headers); err != nil {
		log.Println("failed to write headers")
		return err
	}

	if _, err := w.WriteBody(body); err != nil {
		log.Println("failed to write body")
		return err
	}

	return nil
}

func (w *Writer) WriteChunkedBody(data []byte) (int, error) {
	hex := fmt.Sprintf("%X", len(data))

	buf := bytes.Buffer{}
	buf.Write([]byte(hex))
	buf.Write([]byte("\r\n"))
	buf.Write(data)
	buf.Write([]byte("\r\n"))

	return w.w.Write(buf.Bytes())
}

func (w *Writer) WriteChunkedBodyDone(trailers headers.Headers) error {
	if _, err := w.w.Write([]byte("0\r\n")); err != nil {
		return err
	}

	if err := w.WriteHeaders(trailers); err != nil {
		return err
	}

	return nil
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	var message string
	switch statusCode {
	case StatusOK:
		message = "OK"
	case StatusBadRequest:
		message = "Bad Request"
	case StatusNotFound:
		message = "Not Found"
	case StatusInternalServerError:
		message = "Internal Server Error"
	default:
		message = "Invalid Status Code"
	}

	line := fmt.Sprintf("HTTP/1.1 %v %s\r\n", statusCode, message)
	_, err := w.w.Write([]byte(line))
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for key, value := range headers {
		line := fmt.Sprintf("%s: %s\r\n", key, value)
		if _, err := w.w.Write([]byte(line)); err != nil {
			return err
		}
	}
	_, err := w.w.Write([]byte("\r\n"))
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.w.Write(p)
}

func GetDefaultHeaders(contentLen int, contentType string) headers.Headers {
	headers := headers.Headers{}

	headers["Content-Length"] = strconv.Itoa(contentLen)
	headers["Connection"] = "close"
	headers["Content-Type"] = contentType

	return headers
}
