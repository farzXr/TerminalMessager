package listener

import (
	"TerminalMessagerServer/internal/handler"
	"log"
	"net"
)

func InitListener() {
	ls, err := net.Listen("tcp", ":80")
	if err != nil {
		log.Fatal("Не удалось запустить сервер на 80 порт: ", err)
	}
	defer ls.Close()
	log.Println("Сервер запушен на 80 порту")
	for {
		conn, err := ls.Accept()
		if err != nil {
			log.Println("Ошибка разрешения подключения: ", err)
		}
		go handler.InitHandler(conn)
	}
}
