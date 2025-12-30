package main

import (
	"flag"
	"fmt"
	"net"
)

// Ensures gofmt doesn't remove the "net" import in stage 1 (feel free to remove this!)
var _ = net.ListenUDP

func main() {
	resolver := flag.String("resolver", "", "")
	flag.Parse()

	if *resolver != "" {
		SetRemoteDNSAddr(*resolver)
	}

	fmt.Println("Logs from your program will appear here!")

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	handler := NewDNSHandler()
	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		receivedData := string(buf[:size])
		fmt.Printf("Received %d bytes from %s: %s\n", size, source, receivedData)

		dnsMessage := ParseDNSMessage([]byte(receivedData))

		fmt.Println("Got ...")
		dnsMessage.Print()

		processedMessage, err := handler.Handle(dnsMessage)
		if err != nil {
			fmt.Println("Error handling DNS message:", err)
			continue
		}

		fmt.Println("After handling ...")
		processedMessage.Print()

		if err != nil {
			fmt.Println("Error handling DNS message:", err)
			continue
		}

		// Create an empty response
		response := processedMessage.Serialize()

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
