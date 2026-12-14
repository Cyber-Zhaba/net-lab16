// Команда webserver — раздаёт статические HTML-страницы клиента и дашборда
// (лаба 16). Своего прикладного бэкенда у фронтендов нет: они общаются
// с кошельками напрямую по WebSocket. Этот сервер только отдаёт файлы из web/.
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
