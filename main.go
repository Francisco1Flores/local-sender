package main

import ("net"
		"os"
		"fmt")

func getArg(index uint32) string {
	if (index >= len(os.Args)) {
		return "";
	}
	return os.args[index]
}

func printUsage() {
	fmt.Println("TODO: usage")
}

func main() {
	args := os.Args

	if (len(args) == 1) {
		printUsage()
		os.Exit(1)
	}

	if (getArg(1) == "send") {
		// TODO: check the path of the next directories
		srcDir := getArg(2)

		connection, err := net.Dial("tcp", "192.168.100.153:8080")
		if err != nil {
			fmt.Println("Error al conectarse al servidor")
			os.Exit(1)
		}

	} else if (getArg(1) == "is" || getArg(1) == "init-server") {
		initServer()
	} else if (getArg(1) == "cs" || getArg(1) == "close-server") {
		closeServer()
	} else {
		printUsage()
		os.Exit(1);
	}
}
