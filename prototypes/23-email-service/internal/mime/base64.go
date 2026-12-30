package mime

import (
	"errors"
	"strings"
)

// Base64, because mail was designed for 7-bit text: attachments travel as
// letters. Three bytes (24 bits) become four characters of 6 bits each, so the
// data grows by a third.

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func Base64Encode(data []byte) string {
	var out strings.Builder
	for i := 0; i < len(data); i += 3 {
		var group uint32
		n := min(3, len(data)-i)
		for j := range n {
			group |= uint32(data[i+j]) << (16 - 8*j)
		}
		for j := range 4 {
			if j <= n { // n bytes need n+1 characters
				out.WriteByte(alphabet[group>>(18-6*j)&63])
			} else {
				out.WriteByte('=') // padding
			}
		}
	}
	return out.String()
}

// Base64Decode ignores line breaks: collect 6 bits at a time, emit every 8.
func Base64Decode(s string) ([]byte, error) {
	out := []byte{}
	var acc, bits uint32
	for _, c := range []byte(s) {
		if c == '\r' || c == '\n' {
			continue
		}
		if c == '=' {
			break
		}
		v := strings.IndexByte(alphabet, c)
		if v < 0 {
			return nil, errors.New("bad base64")
		}
		acc, bits = acc<<6|uint32(v), bits+6
		if bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>bits))
		}
	}
	return out, nil
}
