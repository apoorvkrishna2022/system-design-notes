package mime

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestBase64MatchesStandard(t *testing.T) {
	data := []byte{0, 1, 2, 250, 251, 252, 253, 254, 255, 'a'}
	for n := range len(data) + 1 {
		want := base64.StdEncoding.EncodeToString(data[:n])
		got := Base64Encode(data[:n])
		back, err := Base64Decode(got)
		if got != want || err != nil || !bytes.Equal(back, data[:n]) {
			t.Fatal(n, got, want, err)
		}
	}
}

func TestRoundTripAndInjection(t *testing.T) {
	m := Message{Headers: map[string]string{"Subject": "a\r\nBcc: evil"}, Body: "one\ntwo\n",
		Attachments: []Part{{"f.bin", bytes.Repeat([]byte{7, 8}, 200)}}}
	got, err := Parse(m.Format())
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != m.Body || got.Headers["Bcc"] != "" || len(got.Attachments) != 1 ||
		!bytes.Equal(got.Attachments[0].Data, m.Attachments[0].Data) || got.Attachments[0].Name != "f.bin" {
		t.Fatalf("%+v", got)
	}
}
