package main

import (
	"fmt"
	"net"
)

func managerClientConnection(client net.Conn) {
	client.Write([]byte("Hola desde el servidor!\n"))
	userConnections = append(userConnections, client) // con append agregamos la conexión del cliente a la lista de conexiones
	for {
		// leer mensaje del cliente
		var buff = make([]byte, 1024)
		_, err := client.Read(buff)
		if err != nil {
			// cliente desconectado o error de lectura; salir de la goroutine
			return
		}
		// mostrar mensaje del cliente
		writemessageToAllClients(buff)
	}
}

func writemessageToAllClients(message []byte) {
	for _, conn := range userConnections {
		conn.Write(message)
	}
}

func main() {
	// inicio de servidor
	port := ":8000" // puerto del servidor en string
	server, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("listen error:", err)
		return
	}
	defer server.Close()
	fmt.Printf("server listening on %s\n", port)

	// clientes
	for {
		fmt.Println("esperando un cliente...")
		// aceptar conexiones
		client, err := server.Accept()
		if err != nil {
			fmt.Println("listen error:", err)
			return
		}
		fmt.Println("cliente conectado:", client.RemoteAddr()) //clent.RemoteAddr() obtiene la dirección del cliente
		defer client.Close()

		// manejar conexión de cliente
		go managerClientConnection(client) // go routine para manejar múltiples clientes
	}

}
