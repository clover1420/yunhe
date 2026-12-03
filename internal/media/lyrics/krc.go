package lyrics

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

// krcKey is what Kugou's KRC lyrics are XORed with, after their "krc1".
var krcKey = []byte{64, 71, 97, 119, 94, 50, 116, 71, 81, 54, 49, 45, 206, 210, 110, 105}

// DecodeKRC turns a KRC file, as Kugou's lyrics server sends it (base64 of
// "krc1", then the XORed zlib stream), into its text.
func DecodeKRC(content string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
	if err != nil {
		return "", err
	}
	if len(raw) < 5 || string(raw[:4]) != "krc1" {
		return "", errors.New("lyrics: not a KRC file")
	}
	raw = raw[4:]
	for i := range raw {
		raw[i] ^= krcKey[i%len(krcKey)]
	}
	z, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer z.Close()
	b, err := io.ReadAll(io.LimitReader(z, 4<<20))
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(string(b), string(rune(0xfeff))), nil
}
