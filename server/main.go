package main

import ("net"
		"os"
		"fmt")

type Header struct {
	size uint64
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("error creando conexion")
		os.Exit(1)
	}
	fmt.Println("Servidor corriendo en puerto 8080")

	connections = make([]net.Conn, 0)
	defer closeConnections()
	for {
		fmt.Println("Esperando conexion ...")
		conn, err := listener.Accept()
		if err != nil {
			fmt.Print("error aceptando conexion")
			continue
		}
		fmt.Println("Conexion aceptada")

		connections = append(connections, conn)
		go handleConnection(conn)
	}
}

const (
	send  = 1
	askId = 2
)

const headerSize = 16
const dataBuffSize = 1024 * 1024 * 100 

func getId() string {
	return "pancho el mas capo"
}

func makeHeader(headerBuff []byte) {

}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	headerBuff := make([]byte, headerSize)
	dataBuff := make([]byte, dataBuffSize)

	size, err := conn.Read(buff)
	if err != nil || size == 0 {
		// TODO: envair mensaje de error al leer al cliente
		return
	}
	info := makeHeader(headerBuff)

	action := buff[0]
	if action == askId {
		conn.Write([]byte(getId()))
	} else if action == send {

		dataSize := info.dataSize
		totalDataRead = 0
		dataRead := 0
		for totalDataRead < dataSize {
			dataRead = conn.Read(dataBuff)
			totalDataRead += dataRead

		}
	}

}


func closeConnections() {
	for _, conn := range connections {
		conn.Close()
	}
}
