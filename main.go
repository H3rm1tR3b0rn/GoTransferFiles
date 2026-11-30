package main

import (
	"fmt"
	"gotransferfiles/helper"
	mystrings "gotransferfiles/mycustomstrings"
	"os"
	"strings"
)

func main() {
	var prog_name string
	var mode string
	var bytes_sent int
	var hash string
	var err error

	prog_name = mystrings.RecoverStringFromNegativeIndex(strings.Split(os.Args[0], "/"), -1)

	if len(os.Args) < 2 {
		helper.Usage(prog_name)
	} else {
		mode = os.Args[1]
	}

	switch mode {
	case "send":
		bytes_sent, hash, err = SendFile()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Hash of file: %s\n", hash)
		fmt.Printf("Bytes sent: %d\n", bytes_sent)
	case "recv":
	}

}

func SendFile() (bytes_sent int, hash string, err error) {
	bytes_sent = 1
	hash = "example_hash"
	err = nil
	return
}
