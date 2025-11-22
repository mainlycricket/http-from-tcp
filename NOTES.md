### Open a TCP connection

```sh
nc -w 1 127.0.0.1 42069
```

- `nc`: netcat
- `-w 1`: waiting for 1 second before timing out
- `127.0.0.1`: Address for connection
- `42069`: Port for connection

### Listen for UDP packets

```sh
nc -u -l 42069
```

- `nc`: netcat
- `-u`: UDP flag (default TCP)
- `-l`: listen mode
- `42069`: PORT

### HTTP Request

1. start-line CRLF: `GET /goodies HTTP/1.1\r\n`
2. field-line CRLF: `Host: localhost:42069\r\n`
3. CRLF: `\r\n`
4. message-body: `{"flavor":"dark mode"}`

### HTTP GET request

```plain
GET /goodies HTTP/1.1       # start-line CRLF
Host: localhost:42069       # *( field-line CRLF )
User-Agent: curl/7.81.0     # *( field-line CRLF )
Accept: */*                 # *( field-line CRLF )
                            # CRLF
                            # [ message-body ] (empty)
```

### HTTP POST request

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

### Send Requests using curl

```sh
curl -H "Content-Type: application/json" -H "Key1: value1" -H "kEy1: value2" -H "Content-Length: 39" -d '{"type": "dark mode", "size": "medium"}' http://localhost:42069/path
```

### Send HTTP requests using netcat

```sh
echo -ne "GET /httpbin/x?x=500 HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\nContent-Length: 0\r\n\r\n" | nc localhost 42069
```

```sh
echo -ne "GET /myproblem HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\n\r\n" | nc localhost 42069
```

### Headers

#### Keys

- Keys are case-insensitive
- Keys can contain alphabets, digits and special symbols from `` !#$%&\*+-.^_`|~  ``
- A key can be used multiple times in headers. While parsing, the values will be separated by a comma
