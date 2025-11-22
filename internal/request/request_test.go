package request

import (
	"io"
	"reflect"
	"testing"

	"github.com/mainlycricket/http-from-tcp/internal/headers"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := min(cr.pos+cr.numBytesPerRead, len(cr.data))
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n
	if n > cr.numBytesPerRead {
		n = cr.numBytesPerRead
		cr.pos -= n - cr.numBytesPerRead
	}
	return n, nil
}

func TestRequestFromReader(t *testing.T) {
	type args struct {
		reader io.Reader
	}
	tests := []struct {
		name    string
		args    args
		want    *Request
		wantErr bool
	}{
		{
			name: "valid 3 bytes read",
			args: args{
				reader: &chunkReader{
					data:            "POST / HTTP/1.1\r\nHost: localhost:42069\r\nContent-Length: 13\r\nAccept: */*\r\n\r\nhello world!\n",
					numBytesPerRead: 3,
				},
			},
			want: &Request{
				RequestLine: RequestLine{
					Method:        "POST",
					RequestTarget: "/",
					HttpVersion:   "1.1",
				},
				Headers: headers.Headers{
					"host":           "localhost:42069",
					"content-length": "13",
					"accept":         "*/*",
				},
				Body:       []byte("hello world!\n"),
				bodyLength: 13,
				state:      3,
			},
			wantErr: false,
		},
		{
			name: "valid 1 bytes read",
			args: args{
				reader: &chunkReader{
					data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
					numBytesPerRead: 1,
				},
			},
			want: &Request{
				RequestLine: RequestLine{
					Method:        "GET",
					RequestTarget: "/coffee",
					HttpVersion:   "1.1",
				},
				Headers: headers.Headers{
					"host":       "localhost:42069",
					"user-agent": "curl/7.81.0",
					"accept":     "*/*",
				},
				Body:  nil,
				state: 3,
			},
			wantErr: false,
		},
		{
			name: "invalid smaller request body",
			args: args{
				reader: &chunkReader{
					data:            "POST / HTTP/1.1\r\nHost: localhost:42069\r\nContent-Length: 15\r\nAccept: */*\r\n\r\nhello world!\n",
					numBytesPerRead: 3,
				},
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RequestFromReader(tt.args.reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("RequestFromReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RequestFromReader() = %v, want %v", got, tt.want)
			}
		})
	}
}
