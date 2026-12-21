//go:build go1.27

package snowflake

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"strconv"
)

// MarshalJSONTo marshals the snowflake ID into a JSON string.
// It implements [encoding/json/v2.MarshalerTo] and is preferred over [ID.MarshalJSON] by encoding/json/v2.
func (id ID) MarshalJSONTo(enc *jsontext.Encoder) error {
	var buf [22]byte // two quotes and at most 20 digits
	b := append(buf[:0], '"')
	b = strconv.AppendUint(b, uint64(id), 10)
	b = append(b, '"')
	return enc.WriteValue(b)
}

// UnmarshalJSONFrom unmarshals the snowflake ID from a JSON string, or from a JSON number if [AllowUnquoted] is set.
// JSON null and 0 leave the ID unchanged.
// It implements [encoding/json/v2.UnmarshalerFrom] and is preferred over [ID.UnmarshalJSON] by encoding/json/v2.
func (id *ID) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	v, err := dec.ReadValue()
	if err != nil {
		return err
	}

	var digits []byte
	switch v.Kind() {
	case 'n':
		return nil
	case '"':
		digits = v[1 : len(v)-1]
		if bytes.IndexByte(digits, '\\') >= 0 {
			// Escaped digits are valid JSON but never sent by Discord, take the slow path.
			s, err := strconv.Unquote(string(v))
			if err != nil {
				return fmt.Errorf("failed to unquote snowflake: %w", err)
			}
			digits = []byte(s)
		}
	case '0':
		if bytes.Equal(v, zeroBytes) {
			return nil
		}
		if !AllowUnquoted {
			return fmt.Errorf("failed to unquote snowflake: %w", strconv.ErrSyntax)
		}
		digits = v
	default:
		return fmt.Errorf("failed to unquote snowflake: %w", strconv.ErrSyntax)
	}

	n, ok := parseUint64(digits)
	if !ok {
		// Use strconv for the error, this allocates but only on invalid input.
		_, err = strconv.ParseUint(string(digits), 10, 64)
		return fmt.Errorf("failed to parse snowflake as uint64: %w", err)
	}
	*id = ID(n)
	return nil
}

// parseUint64 parses b as a base 10 uint64 without allocating.
func parseUint64(b []byte) (uint64, bool) {
	if len(b) == 0 || len(b) > 20 {
		return 0, false
	}
	var n uint64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		d := uint64(c - '0')
		if n > (^uint64(0)-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, true
}
