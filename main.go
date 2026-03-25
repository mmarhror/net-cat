package main

import (
	"fmt"
	"net"
	"os"
	"server/server"
)

func Welcome() string {
	content, err := os.ReadFile("server/welcome.txt")
	if err != nil {
		return ""
	}
	return string(content)
}

func main() {
	port := "8989"
	if len(os.Args) == 2 {
		port = os.Args[1]
	} else if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	stream, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Listening on port :%v\n", port)
	welcome := Welcome()
	for {
		connection, err := stream.Accept()
		if err != nil {
			fmt.Println(err)
			return
		}
		go server.UserHandler(connection, welcome)
	}
}
