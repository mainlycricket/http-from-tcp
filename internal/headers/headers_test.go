package headers

import (
	"reflect"
	"testing"
)

func TestHeaders_Parse(t *testing.T) {
	type args struct {
		data []byte
	}
	tests := []struct {
		name     string
		h        Headers
		args     args
		wantN    int
		wantDone bool
		wantErr  bool
		wantH    Headers
	}{
		{
			name:     "simple valid header",
			h:        Headers{},
			args:     args{data: []byte("Host: localhost:42069\r\n\r\n")},
			wantErr:  false,
			wantDone: false,
			wantN:    23,
			wantH:    Headers{"host": "localhost:42069"},
		},
		{
			name:     "invalid header key char",
			h:        Headers{},
			args:     args{data: []byte("H©st: localhost:42069\r\n\r\n")},
			wantErr:  true,
			wantDone: false,
			wantN:    0,
			wantH:    Headers{},
		},
		{
			name:     "multiple values for same key",
			h:        Headers{},
			args:     args{data: []byte("Key1: value1\r\nKEY1: value2\r\nkey1: value3\r\n\r\n")},
			wantErr:  false,
			wantDone: false,
			wantN:    42,
			wantH:    Headers{"key1": "value1,value2,value3"},
		},
		{
			name:     "invalid header",
			h:        Headers{},
			args:     args{data: []byte("       Host : localhost:42069       \r\n\r\n")},
			wantErr:  true,
			wantDone: false,
			wantN:    0,
			wantH:    Headers{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotN, gotDone, err := tt.h.Parse(tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Headers.Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotN != tt.wantN {
				t.Errorf("Headers.Parse() gotN = %v, want %v", gotN, tt.wantN)
			}
			if gotDone != tt.wantDone {
				t.Errorf("Headers.Parse() gotDone = %v, want %v", gotDone, tt.wantDone)
			}
			if !reflect.DeepEqual(tt.h, tt.wantH) {
				t.Errorf("Headers.Parse() gotH = %v, wantH %v", tt.h, tt.wantH)
			}
		})
	}
}
