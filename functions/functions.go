package functions

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"os"
)

func CalcSha256(filename string) (sha256string string, err error) {
	var f *os.File
	var h hash.Hash
	f, err = os.Open(filename)
	if err != nil {
		return "", err
	}

	defer f.Close()

	h = sha256.New()

	sha256string = fmt.Sprintf("%x", h.Sum(nil))

	return sha256string, nil
}
