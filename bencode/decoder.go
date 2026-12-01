// Package bencode unmarshals bencoded data from .torrent files and tracker responses.
package bencode

import (
	"bytes"
	"errors"
	"fmt"
	"math"
)

// ErrMalformed is returned when bencoded input violates BEP 0003 syntax or bounds.
var ErrMalformed = errors.New("malformed bencode")

const maxDepth = 512

type decoder struct {
	data    []byte
	pos     int
	depth   int
	infoRaw []byte
}

// Unmarshal decodes bencoded data in a single pass. If the top-level value is a
// dictionary containing an "info" key, infoHash holds its raw bencoded bytes.
func Unmarshal(b []byte) (bc interface{}, infoHash []byte, err error) {
	if len(b) == 0 {
		return nil, nil, fmt.Errorf("%w: empty input, no data found", ErrMalformed)
	}

	d := decoder{data: b}
	val, err := d.parse()
	if err != nil {
		return nil, nil, err
	}
	if d.pos != len(d.data) {
		return nil, nil, fmt.Errorf("%w: trailing data", ErrMalformed)
	}

	return val, d.infoRaw, nil
}

func (d *decoder) parse() (interface{}, error) {
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("%w: unexpected end of input", ErrMalformed)
	}

	switch firstChar := d.data[d.pos]; {
	case firstChar == 'l':
		return d.parseList()
	case firstChar >= '0' && firstChar <= '9':
		return d.parseString()
	case firstChar == 'i':
		return d.parseInt()
	case firstChar == 'd':
		return d.parseDict()
	default:
		return nil, fmt.Errorf("%w: unexpected byte %q", ErrMalformed, firstChar)
	}
}

func (d *decoder) parseDict() (map[string]interface{}, error) {
	d.depth++
	if d.depth > maxDepth {
		d.depth--
		return nil, fmt.Errorf("%w: max nesting depth exceeded", ErrMalformed)
	}

	isTopLevel := d.depth == 1
	d.pos++ // consume 'd'
	dict := make(map[string]interface{})

	for {
		if d.pos >= len(d.data) {
			d.depth--
			return nil, fmt.Errorf("%w: unterminated dictionary", ErrMalformed)
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			d.depth--
			return dict, nil
		}

		key, err := d.parseString()
		if err != nil {
			d.depth--
			return nil, err
		}
		if _, exists := dict[key]; exists {
			d.depth--
			return nil, fmt.Errorf("%w: duplicate dictionary key %q", ErrMalformed, key)
		}

		valStart := d.pos
		val, err := d.parse()
		if err != nil {
			d.depth--
			return nil, err
		}
		if isTopLevel && key == "info" {
			d.infoRaw = d.data[valStart:d.pos]
		}
		dict[key] = val
	}
}

func (d *decoder) parseList() ([]interface{}, error) {
	d.depth++
	if d.depth > maxDepth {
		d.depth--
		return nil, fmt.Errorf("%w: max nesting depth exceeded", ErrMalformed)
	}

	d.pos++ // consume 'l'
	if d.pos < len(d.data) && d.data[d.pos] == 'e' {
		d.pos++
		d.depth--
		return []interface{}{}, nil
	}

	list := make([]interface{}, 0, 4)
	for {
		if d.pos >= len(d.data) {
			d.depth--
			return nil, fmt.Errorf("%w: unterminated list", ErrMalformed)
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			d.depth--
			return list, nil
		}

		val, err := d.parse()
		if err != nil {
			d.depth--
			return nil, err
		}
		list = append(list, val)
	}
}

func (d *decoder) parseInt() (int64, error) {
	start := d.pos + 1
	endRel := bytes.IndexByte(d.data[start:], 'e')
	if endRel < 0 {
		return 0, fmt.Errorf("%w: unterminated integer", ErrMalformed)
	}
	if endRel == 0 {
		return 0, fmt.Errorf("%w: bad integer", ErrMalformed)
	}

	numBytes := d.data[start : start+endRel]
	neg := false
	if numBytes[0] == '-' {
		neg = true
		numBytes = numBytes[1:]
		if len(numBytes) == 0 || numBytes[0] == '0' {
			return 0, fmt.Errorf("%w: bad integer", ErrMalformed)
		}
	} else if numBytes[0] == '0' && len(numBytes) > 1 {
		return 0, fmt.Errorf("%w: leading zero in integer", ErrMalformed)
	}

	var limit uint64 = math.MaxInt64
	if neg {
		limit = uint64(math.MaxInt64) + 1
	}

	var val uint64
	for _, c := range numBytes {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: invalid integer byte %q", ErrMalformed, c)
		}
		digit := uint64(c - '0')
		if val > (limit-digit)/10 {
			return 0, fmt.Errorf("%w: integer overflow", ErrMalformed)
		}
		val = val*10 + digit
	}

	d.pos = start + endRel + 1
	if neg {
		if val == uint64(math.MaxInt64)+1 {
			return math.MinInt64, nil
		}
		return -int64(val), nil
	}
	return int64(val), nil
}

func (d *decoder) parseString() (string, error) {
	if d.pos >= len(d.data) || d.data[d.pos] < '0' || d.data[d.pos] > '9' {
		return "", fmt.Errorf("%w: invalid string length", ErrMalformed)
	}

	colonRel := bytes.IndexByte(d.data[d.pos:], ':')
	if colonRel <= 0 {
		return "", fmt.Errorf("%w: missing string colon", ErrMalformed)
	}

	lenBytes := d.data[d.pos : d.pos+colonRel]
	if lenBytes[0] == '0' && len(lenBytes) > 1 {
		return "", fmt.Errorf("%w: leading zero in string length", ErrMalformed)
	}

	const maxInt = int(^uint(0) >> 1)
	var strLen int
	for _, c := range lenBytes {
		if c < '0' || c > '9' {
			return "", fmt.Errorf("%w: invalid string length byte %q", ErrMalformed, c)
		}
		digit := int(c - '0')
		if strLen > (maxInt-digit)/10 {
			return "", fmt.Errorf("%w: string length overflow", ErrMalformed)
		}
		strLen = strLen*10 + digit
	}

	strStart := d.pos + colonRel + 1
	if strLen > len(d.data)-strStart {
		return "", fmt.Errorf("%w: string length exceeds data bounds", ErrMalformed)
	}

	s := string(d.data[strStart : strStart+strLen])
	d.pos = strStart + strLen
	return s, nil
}

// InfoHashBytes extracts the raw bencoded bytes of the top-level "info" value.
func InfoHashBytes(b []byte) ([]byte, error) {
	if len(b) == 0 || b[0] != 'd' {
		return nil, fmt.Errorf("%w: expected dictionary", ErrMalformed)
	}

	d := decoder{data: b, pos: 1, depth: 1}
	seen := make(map[string]struct{})
	for d.pos < len(d.data) && d.data[d.pos] != 'e' {
		key, err := d.parseString()
		if err != nil {
			return nil, err
		}
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%w: duplicate dictionary key %q", ErrMalformed, key)
		}
		seen[key] = struct{}{}

		valStart := d.pos
		if _, err := d.parse(); err != nil {
			return nil, err
		}

		if key == "info" {
			return d.data[valStart:d.pos], nil
		}
	}

	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("%w: unterminated dictionary", ErrMalformed)
	}
	return nil, errors.New("no info key found")
}
