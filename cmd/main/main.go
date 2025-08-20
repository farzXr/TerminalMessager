package main

import (
	"TerminalMessagerServer/internal/listener"
	customLog "TerminalMessagerServer/log"
	"log"
)

func main() {

	file := customLog.InitFile()
	defer file.Close()
	log.Println("---------------Новая сессия--------------------")
	listener.InitListener()
}
