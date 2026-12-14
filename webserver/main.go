// Команда webserver — раздаёт статику web/ (клиент и дашборд). Своего
// прикладного бэкенда у фронтендов нет: они ходят к кошелькам по WebSocket.
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес прослушивания HTTP")
	dir := flag.String("dir", "web", "каталог со статикой")
	flag.Parse()

	log.Printf("раздаю %s на %s (/, /client.html, /dashboard.html)", *dir, *addr)
	if err := http.ListenAndServe(*addr, http.FileServer(http.Dir(*dir))); err != nil {
		log.Fatalf("не удалось запустить сервер: %v", err)
	}
}
