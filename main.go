package main

import (
	"fmt"
	"gotransferfiles/functions"
	"gotransferfiles/helper"
	mystrings "gotransferfiles/mycustomstrings"
	"io"
	"os"
	"strings"
)

func main() {
	var prog_name string
	var mode string
	var bytes_sent int
	var hash string
	var filename string
	var err error

	prog_name = mystrings.NegIndex(strings.Split(os.Args[0], "/"), -1)

	if len(os.Args) < 2 {
		helper.Usage(prog_name)
	} else {
		mode = os.Args[1]
	}

	if mode == "send" && len(os.Args) != 3 {
		helper.Usage(prog_name)
	}

	switch mode {
	case "send":
		if len(os.Args) != 3 {
			helper.Usage(prog_name)
			os.Exit(1)
		}
		filename = os.Args[2]
		bytes_sent, hash, err = SendFile(filename)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Filename     : %s\n", filename)
		fmt.Printf("Hash of file : %s\n", hash)
		fmt.Printf("Bytes sent   : %d\n", bytes_sent)
	case "recv":
		err = RecvFiles()
		if err != nil {
			fmt.Println(err)
			return
		}
		return
	}

}

func SendFile(filename string) (bytes_sent int, hash string, err error) {
	var chunk_size = 1460
	var file *os.File
	var buffer []byte

	hash, err = functions.CalcSha256(filename)
	bytes_sent = 0

	file, err = os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	buffer = make([]byte, chunk_size)

	// Create socket
	// Send filename
	// Send hash
	// Send bytes from file

	for {
		_, err = io.ReadFull(file, buffer)

		//fmt.Printf("Bytes readed:%d\n", bytes_readed)

		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
	}

	// Close socket
	err = nil
	return
}

func RecvFiles() (err error) {
	return nil
}
