package main

import (
	"log"
	"net"
	"time"
)

func do(conn net.Conn) {

	// conn.Read and conn.Write are also blocking system calls
	buf := make([]byte,1024)

	_,err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Processing Request")

	// Simulate processing
	time.Sleep(10*time.Second)

	conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n Hello World!\r\n"))

	log.Println("Response sent")

	conn.Close()
}

func main(){

	listener, err := net.Listen("tcp", ":1729")

	if err != nil {
		log.Fatal(err)

	}

	for {
		// listener.Accept is a blocking system call
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Accepted connection")
		go do(conn)
		
	}
}