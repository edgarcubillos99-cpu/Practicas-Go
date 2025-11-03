package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func readmessage(conn net.Conn) {
	for {
		var message = make([]byte, 1024)
		_, err := conn.Read(message)
		if err != nil {
			panic(err)
		}
		println("Mensaje del servidor: " + string(message))
	}
}

func writemessage(conn net.Conn) {
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		// cada vez que el usuario ingrese un mensaje, lo enviamos al servidor
		var text = scanner.Text()

		_, err := conn.Write([]byte(text))
		if err != nil {
			panic(err)
		}
	}
}

func main() {
	// conectar al servidor
	serverconn, err := net.Dial("tcp", "localhost:8000") // dirección y puerto del servidor
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer serverconn.Close()

	// escuchar mensaje del servidor
	go readmessage(serverconn) // go routine para escuchar mensajes del servidor sin cerrar
	writemessage(serverconn)
}
