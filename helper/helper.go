package helper

import "fmt"

func Usage(prog string) {
	fmt.Printf("Usage:\n")
	send_help(prog)
	recv_help(prog)
	fmt.Printf("Examples:\n")
	send_example(prog)
	recv_example(prog)
}

// Send Help
func SendHelp(prog string) {
	send_help(prog)
	send_example(prog)
}

func send_help(prog string) {
	fmt.Printf("\t./%s send <remote-ip>:<port> <file>\n", prog)
}

func send_example(prog string) {
	fmt.Printf("\t./%s send 10.10.10.10:8000 /etc/passwd\n", prog)
}

// Recv Help
func RecvHelp(prog string) {
	recv_help(prog)
	recv_example(prog)
}

func recv_help(prog string) {
	fmt.Printf("\t./%s recv <port-to-open>\n", prog)
}

func recv_example(prog string) {
	fmt.Printf("\t./%s recv 1338\n", prog)
}

// SendAll Help
