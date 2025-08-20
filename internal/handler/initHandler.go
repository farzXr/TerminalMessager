package handler

import (
	"bufio"
	"log"
	"net"
)

func InitHandler(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		log.Println(line)
	}
}
