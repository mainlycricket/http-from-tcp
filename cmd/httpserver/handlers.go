package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/mainlycricket/http-from-tcp/internal/headers"
	"github.com/mainlycricket/http-from-tcp/internal/request"
	"github.com/mainlycricket/http-from-tcp/internal/response"
)

func yourProblemHandler(w *response.Writer, _ *request.Request) {
	html :=
		`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`

	headers := response.GetDefaultHeaders(len(html), "text/html")
	w.WriteResponse(response.StatusBadRequest, headers, []byte(html))
}

func myProblemHandler(w *response.Writer, _ *request.Request) {
	html :=
		`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`

	headers := response.GetDefaultHeaders(len(html), "text/html")
	w.WriteResponse(response.StatusInternalServerError, headers, []byte(html))
}

func okHandler(w *response.Writer, _ *request.Request) {
	html :=
		`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`

	headers := response.GetDefaultHeaders(len(html), "text/html")
	w.WriteResponse(response.StatusOK, headers, []byte(html))
}

func httpBinHandler(w *response.Writer, r *request.Request) {
	x := r.RequestLine.Query["x"]
	parsedX := 1
	if len(x) > 0 {
		parsed, err := strconv.Atoi(x[0])
		if err != nil {
			log.Println(`error converting number:`, err)
			message := "Invalid value of x"
			headers := response.GetDefaultHeaders(len(message), "text/plain")
			w.WriteResponse(response.StatusBadRequest, headers, []byte(message))
			return
		}
		parsedX = parsed
	}

	url := fmt.Sprintf(`https://httpbin.org/stream/%d`, parsedX)
	resp, err := http.Get(url)
	if err != nil {
		log.Println(`error doing request:`, err)
		message := err.Error()
		headers := response.GetDefaultHeaders(len(message), "text/plain")
		w.WriteResponse(response.StatusBadRequest, headers, []byte(message))
		return
	}

	if resp.StatusCode != http.StatusOK {
		log.Println(`request non 200:`, resp.StatusCode)
		message := "request failed"
		headers := response.GetDefaultHeaders(len(message), "text/plain")
		w.WriteResponse(response.StatusBadRequest, headers, []byte(message))
		return
	}

	defer resp.Body.Close()

	w.WriteStatusLine(response.StatusOK)
	w.WriteHeaders(headers.Headers{
		"Transfer-Encoding": "chunked",
		"Content-Type":      "application/json",
		"Trailer":           "X-Content-SHA256, X-Content-Length",
	})

	var data []byte

	for {
		chunk := make([]byte, 1024)
		n, err := resp.Body.Read(chunk)
		if io.EOF == err {
			break
		}
		if err != nil {

		}
		if _, err = w.WriteChunkedBody(chunk[:n]); err != nil {
			log.Println("error while writing chunk", err)
		}
		data = append(data, chunk[:n]...)
	}

	var hash []byte
	for _, x := range sha256.Sum256(data) {
		hash = append(hash, x)
	}

	trailers := headers.Headers{
		"X-Content-SHA256": string(hash),
		"X-Content-Length": strconv.Itoa(len(data)),
	}

	if err := w.WriteChunkedBodyDone(trailers); err != nil {
		log.Println("error while writing body done", err)
	}
}

func videoHandler(w *response.Writer, r *request.Request) {
	basePath, err := os.Getwd()
	if err != nil {
		log.Println("error while getting current directory:", err)
		message := "Something went wrong"
		headers := response.GetDefaultHeaders(len(message), "text/plain")
		w.WriteResponse(response.StatusBadRequest, headers, []byte(message))
	}

	videoPath := filepath.Join(basePath, "assets", "video.mp4")
	videoBytes, err := os.ReadFile(videoPath)
	if err != nil {
		log.Println("error while reading file:", err)
		message := "Something went wrong"
		headers := response.GetDefaultHeaders(len(message), "text/plain")
		w.WriteResponse(response.StatusBadRequest, headers, []byte(message))
	}

	headers := response.GetDefaultHeaders(len(videoBytes), "video/mp4")
	w.WriteResponse(response.StatusOK, headers, videoBytes)
}
