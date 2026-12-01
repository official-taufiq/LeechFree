package bencode

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestUnmarshalValid(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		wantVal  interface{}
		wantInfo []byte
	}{
		{
			name:    "zero integer",
			input:   []byte("i0e"),
			wantVal: int64(0),
		},
		{
			name:    "positive integer",
			input:   []byte("i42e"),
			wantVal: int64(42),
		},
		{
			name:    "negative integer",
			input:   []byte("i-42e"),
			wantVal: int64(-42),
		},
		{
			name:    "max int64",
			input:   []byte("i" + strconv.FormatInt(math.MaxInt64, 10) + "e"),
			wantVal: int64(math.MaxInt64),
		},
		{
			name:    "min int64",
			input:   []byte("i" + strconv.FormatInt(math.MinInt64, 10) + "e"),
			wantVal: int64(math.MinInt64),
		},
		{
			name:    "empty string",
			input:   []byte("0:"),
			wantVal: "",
		},
		{
			name:    "simple string",
			input:   []byte("4:spam"),
			wantVal: "spam",
		},
		{
			name:    "binary string",
			input:   []byte("4:\x00\xff\x10\x20"),
			wantVal: "\x00\xff\x10\x20",
		},
		{
			name:    "empty list",
			input:   []byte("le"),
			wantVal: []interface{}{},
		},
		{
			name:    "heterogeneous list",
			input:   []byte("l4:spami42elede0:e"),
			wantVal: []interface{}{"spam", int64(42), []interface{}{}, map[string]interface{}{}, ""},
		},
		{
			name:    "empty dict",
			input:   []byte("de"),
			wantVal: map[string]interface{}{},
		},
		{
			name:  "tracker response dict without info",
			input: []byte("d8:intervali1800e5:peers6:\x7f\x00\x00\x01\x1a\xe1e"),
			wantVal: map[string]interface{}{
				"interval": int64(1800),
				"peers":    "\x7f\x00\x00\x01\x1a\xe1",
			},
			wantInfo: nil,
		},
		{
			name:  "torrent dict with info",
			input: []byte("d8:announce15:http://test/ann4:infod6:lengthi1024e4:name4:test12:piece lengthi256e6:pieces20:01234567890123456789ee"),
			wantVal: map[string]interface{}{
				"announce": "http://test/ann",
				"info": map[string]interface{}{
					"length":       int64(1024),
					"name":         "test",
					"piece length": int64(256),
					"pieces":       "01234567890123456789",
				},
			},
			wantInfo: []byte("d6:lengthi1024e4:name4:test12:piece lengthi256e6:pieces20:01234567890123456789e"),
		},
		{
			name:  "nested info key is ignored for infoHash",
			input: []byte("d5:outerd4:info4:teste4:infod4:name3:abcee"),
			wantVal: map[string]interface{}{
				"outer": map[string]interface{}{"info": "test"},
				"info":  map[string]interface{}{"name": "abc"},
			},
			wantInfo: []byte("d4:name3:abce"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotVal, gotInfo, err := Unmarshal(tc.input)
			if err != nil {
				t.Fatalf("Unmarshal(%q) unexpected error: %v", tc.input, err)
			}
			if !reflect.DeepEqual(gotVal, tc.wantVal) {
				t.Fatalf("val mismatch:\ngot:  %#v\nwant: %#v", gotVal, tc.wantVal)
			}
			if !bytes.Equal(gotInfo, tc.wantInfo) {
				t.Fatalf("info mismatch:\ngot:  %q\nwant: %q", gotInfo, tc.wantInfo)
			}
		})
	}
}

func TestUnmarshalInvalid(t *testing.T) {
	deeplyNested := strings.Repeat("l", maxDepth+1) + strings.Repeat("e", maxDepth+1)

	tests := []struct {
		name  string
		input []byte
	}{
		{name: "empty input", input: nil},
		{name: "empty byte slice", input: []byte{}},
		{name: "unexpected byte", input: []byte("x")},
		{name: "trailing data", input: []byte("i42eextra")},
		{name: "unterminated integer", input: []byte("i42")},
		{name: "empty integer", input: []byte("ie")},
		{name: "negative empty integer", input: []byte("i-e")},
		{name: "negative zero", input: []byte("i-0e")},
		{name: "leading zero integer", input: []byte("i03e")},
		{name: "double zero integer", input: []byte("i00e")},
		{name: "negative leading zero", input: []byte("i-03e")},
		{name: "plus sign integer", input: []byte("i+3e")},
		{name: "non-digit in integer", input: []byte("i12ae")},
		{name: "int64 positive overflow", input: []byte("i9223372036854775808e")},
		{name: "int64 negative overflow", input: []byte("i-9223372036854775809e")},
		{name: "huge integer overflow", input: []byte("i99999999999999999999999e")},
		{name: "string missing colon", input: []byte("4spam")},
		{name: "string empty length", input: []byte(":spam")},
		{name: "string leading zero length", input: []byte("03:abc")},
		{name: "string truncated payload", input: []byte("10:abc")},
		{name: "string negative length", input: []byte("-3:abc")},
		{name: "string length overflow", input: []byte("99999999999999999999999:a")},
		{name: "string non-digit in length", input: []byte("1a:bc")},
		{name: "unterminated list", input: []byte("l4:spam")},
		{name: "unterminated dict", input: []byte("d3:foo3:bar")},
		{name: "dict truncated after key", input: []byte("d3:cow")},
		{name: "dict non-string key", input: []byte("di1e3:bare")},
		{name: "dict duplicate key", input: []byte("d3:fooi1e3:fooi2ee")},
		{name: "max nesting depth exceeded", input: []byte(deeplyNested)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, info, err := Unmarshal(tc.input)
			if err == nil {
				t.Fatalf("expected error for %q, got val=%#v info=%q", tc.input, val, info)
			}
			if !errors.Is(err, ErrMalformed) {
				t.Fatalf("expected ErrMalformed, got %v", err)
			}
		})
	}
}

func TestInfoHashBytes(t *testing.T) {
	valid := []byte("d8:announce10:http://a/b4:infod4:name4:test6:lengthi10eee")
	got, err := InfoHashBytes(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []byte("d4:name4:test6:lengthi10ee")
	if !bytes.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}

	// Ensure standalone InfoHashBytes matches Unmarshal infoHash.
	_, fromUnmarshal, err := Unmarshal(valid)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if !bytes.Equal(got, fromUnmarshal) {
		t.Fatalf("InfoHashBytes %q != Unmarshal %q", got, fromUnmarshal)
	}

	// Missing info key in valid dict.
	if _, err := InfoHashBytes([]byte("d3:fooi1ee")); err == nil || errors.Is(err, ErrMalformed) {
		t.Fatalf("expected 'no info key found' error, got %v", err)
	}

	// Empty dict should not panic or hang.
	if _, err := InfoHashBytes([]byte("de")); err == nil || errors.Is(err, ErrMalformed) {
		t.Fatalf("expected 'no info key found' error on empty dict, got %v", err)
	}

	// Malformed inputs should return ErrMalformed and never panic.
	malformed := [][]byte{
		nil,
		{},
		[]byte("i1e"),
		[]byte("d"),
		[]byte("d3:foo"),
		[]byte("d4:infod"),
	}
	for _, in := range malformed {
		if _, err := InfoHashBytes(in); !errors.Is(err, ErrMalformed) {
			t.Fatalf("InfoHashBytes(%q): expected ErrMalformed, got %v", in, err)
		}
	}
}

func BenchmarkUnmarshalTorrent(b *testing.B) {
	// Realistic torrent payload with 1000 pieces (20KB pieces string) and multi-file list.
	pieces := strings.Repeat("0123456789abcdefghij", 1000)
	var buf bytes.Buffer
	buf.WriteString("d8:announce26:http://tracker.example/ann13:creation datei1700000000e4:infod5:filesl")
	for i := 0; i < 50; i++ {
		buf.WriteString("d6:lengthi1048576e4:pathl3:dir8:file.binee")
	}
	buf.WriteString("e4:name11:example.iso12:piece lengthi262144e6:pieces")
	buf.WriteString(strconv.Itoa(len(pieces)))
	buf.WriteByte(':')
	buf.WriteString(pieces)
	buf.WriteString("ee")
	payload := buf.Bytes()

	b.ReportAllocs()
	b.SetBytes(int64(len(payload)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := Unmarshal(payload); err != nil {
			b.Fatal(err)
		}
	}
}
