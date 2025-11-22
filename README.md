This repo is based on the [Primeagen's course](https://www.boot.dev/lessons/b0cebf37-7151-48db-ad8a-0f9399f94c58) in which he teaches to build a simple HTTP 1.1 server, on the top of [TCP](https://pkg.go.dev/net).

### Parsing the HTTP request

- Implemented in the request package: [`/internal/request`](./internal/request/).
- An HTTP utility like curl or web-browser creates a connection with the server (TCP listener).
- It sends the HTTP request in the form of a continuous byte stream over TCP.
- The server (TCP listener) reads the request data in arbitrary-sized segments (chunks).
- Then, the request is parsed to extract the following information:
  - request method, e.g. `GET`
  - request path, e.g. `/home`
  - HTTP version, e.g. `HTTP 1.1`
  - request headers, e.g. `Content-Type: application/json`
  - request body, e.g. `{"flavor":"dark mode"}`

```go
type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
    // ...
}

type Headers map[string]string

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
	Query         map[string][]string
}
```

#### HTTP request format

- An HTTP request contains four parts:
  1. start-line CRLF: `POST /goodies HTTP/1.1\r\n`
  2. field-line CRLF: `Host: localhost:42069\r\n`
  3. CRLF: `\r\n`
  4. message-body: `{"flavor":"dark mode"}`
- The first part contains request method, path & HTTP version, and finally the CRLF `\r\n`
- The second part contains the request headers in the key value pairs, each header separated by a CLRF `\r\n`
- A mandatory CRLF `\r\n` to mark the end of the headers
- An optional message body

#### Example HTTP GET request

```plain
GET /goodies HTTP/1.1       # start-line CRLF
Host: localhost:42069       # *( field-line CRLF )
User-Agent: curl/7.81.0     # *( field-line CRLF )
Accept: */*                 # *( field-line CRLF )
                            # CRLF
                            # [ message-body ] (empty)
```

#### Example HTTP POST request

```plain
POST /coffee HTTP/1.1            # start-line CRLF
Host: localhost:42069            # *( field-line CRLF )
User-Agent: curl/8.6.0           # *( field-line CRLF )
Accept: */*                      # *( field-line CRLF )
Content-Type: application/json   # *( field-line CRLF )
Content-Length: 22               # *( field-line CRLF )
                                 # CRLF
{"flavor":"dark mode"}           # [ message-body ]
```

> [!NOTE]  
> We don't wait for the entire HTTP request stream content to be read before parsing it.
> We parse the request on the fly i.e. if enough content is read for parsing, we parse it, and then move ahead.
> For example, if first part `POST /coffee HTTP/1.1` is read, it is parsed (the information is populated in the Request struct object) and then moves ahead.

### Sending the HTTP response

- Implemented in the response package: [`/internal/response`](./internal/response/).
- HTTP responses can be sent in one continuous stream and in chunked encoding.

#### Continuous Stream Response

- It contains four parts:
  1. Status Line CRLF: `HTTP/1.1 200 OK\r\n`
  2. Headers, separated by CRLF: `Content-Type: text/plain\r\n`
  3. CRLF: `\r\n`
  4. Message body: `Hello World!`
- The first part contains the HTTP version, the status code, status text and finally the CRLF `\r\n`
- The second part contains the response headers in key-value pairs, each separated by a CRLF `\r\n`
- The third part contains a mandatory CRLF `\r\n` to indicate the end of headers
- The fourth part contans the response body

```
HTTP/1.1 200 OK
Connection: close
Content-Length: 1256
Content-Type: text/html

<html> ... </html>
```

#### Chunked Encoding Response

- The format is similar to the continuous stream response, with some changes.
- A header field `Transfer-Encoding: chunked` is added to indicate the chunked encoding.
- The response body is sent as a group of chunks.
- Each chunk includes the size of the chunk (in hexadecimal format), and the actual data.
  ```
      chunk_size\r\n
      actual_data\r\n
  ```
- We also add a last chunk of size zero `0\r\n` to indicate the end of the data
- Optionally, we can also add Trailers in chunked-encoded responses.
- Trailers are the headers fields, whose value is unknown before the entire body is sent.
- For example, `Trailer: X-Content-SHA256, X-Content-Length` means two header fields `X-Content-SHA256` and `X-Content-Length` will be sent after the response body data is sent.

```
HTTP/1.1 200 OK                                                                       # status-line CRLF
Transfer-Encoding: chunked                                                            # field-line CRLF
Trailer: X-Content-SHA256, X-Content-Length                                           # field-line CRLF
                                                                                      # CRLF
2                                                                                     # chunk_size CRLF
Go                                                                                    # chunk_data CRLF
9                                                                                     # chunk_size CRLF
Developer                                                                             # chunk_size CRLF
0                                                                                     # zero_sized_chunk
X-Content-SHA256: 8275aff997d50af45b619644c4d9042e64c16ae7982233e55a500e13d36ff8b0    # field-line CRLF
X-Content-Length: 11                                                                  # field-line CRLF
                                                                                      # CRLF
```

### Server

- Implemented in the server package: `/internal/server`.
- Starts a TCP server, which acts an HTTP server.

```go
type Server struct {
	listener net.Listener
	handlers map[PathKey]Handler
	isClosed atomic.Bool
}

func Serve(port int, handlers map[PathKey]Handler) (*Server, error) {
    // starts a TCP server on the given port
    // for each client connection request, a new go-routine is launced to handle the request
    // the request is parsed, and a handler is assigned based on the method & path
}

type Handler func(w *response.Writer, req *request.Request)

type PathKey struct {
	Method string
	Path   string
}
```

- The usage is demonstrated in [`/cmd/httpserver`](./cmd/httpserver/).

> [!NOTE]  
> I haven't used proper pattern matching for the request path. So, support for path parameters isn't available. Because, the main goal was to understand the HTTP protocol.

### Run

- Open the terminal in the project directory & run the server

```bash
go build -o bin/server ./cmd/httpserver && ./bin/server
```

- Send the following requests from browser:
  - GET http://localhost:42069/ok
  - GET http://localhost:42069/myproblem
  - GET http://localhost:42069/yourproblem
  - GET http://localhost:42069/httpbin/x?x=100
