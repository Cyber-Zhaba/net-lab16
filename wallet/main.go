// Команда wallet — «кошелёк» децентрализованной платёжной системы (лаба 16).
//
// Один процесс = один счёт. Кошелёк:
//   - принимает подключения по WebSocket на /ws (клиент, соседние кошельки, дашборд);
//   - при старте опрашивает жёстко заданный список серверов и запоминает,
//     на каком адресе какой счёт (обнаружение соседей);
//   - проводит переводы: списывает у себя и зачисляет получателю;
//   - ведёт журнал транзакций в памяти (за сессию, без записи в файл).
//
// Система намеренно дырявая: зачисление (credit) принимается без проверки
// отправителя, поэтому счёт можно «надуть» прямым credit'ом (демонстрация атаки).
package main

import (
	"flag"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Cyber-Zhaba/net-lab16/proto"
	"github.com/gorilla/websocket"
)

// defaultPeers — жёстко заданный список адресов, на которых могут крутиться
// кошельки (требование: список серверов захардкожен в коде). Для локального
// запуска переопределяется флагом -peers.
var defaultPeers = []string{
	"185.104.251.226:9016", // net1.yss.su
	"185.102.139.161:9016", // net2.yss.su
	"185.102.139.168:9016", // net3.yss.su
}

// Wallet — состояние одного кошелька.
type Wallet struct {
	account  string
	user     string
	password string

	mu      sync.Mutex          // защищает balance, logs, peers
	balance int64               // текущий остаток
	logs    []proto.LogEntry    // журнал за сессию
	peers   map[string]string   // счёт соседа -> адрес host:port
}

var upgrader = websocket.Upgrader{
	// Клиент и дашборд открываются как статические HTML с другого адреса,
	// поэтому происхождение не ограничиваем.
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	account := flag.String("account", "", "номер счёта кошелька")
	user := flag.String("user", "", "имя пользователя")
	password := flag.String("password", "", "пароль для входа клиента")
	amount := flag.Int64("amount", 0, "начальная сумма на счёте")
	addr := flag.String("addr", ":9016", "адрес прослушивания WebSocket")
	peersFlag := flag.String("peers", "", "список адресов кошельков через запятую (по умолчанию — захардкоженный)")
	flag.Parse()

	if *account == "" || *user == "" {
		log.Fatal("нужны -account и -user")
	}

	peers := defaultPeers
	if *peersFlag != "" {
		peers = splitPeers(*peersFlag)
	}

	w := &Wallet{
		account:  *account,
		user:     *user,
		password: *password,
		balance:  *amount,
		peers:    make(map[string]string),
	}

	log.Printf("кошелёк запущен: счёт=%s пользователь=%s баланс=%d, слушаю %s",
		w.account, w.user, w.balance, *addr)

	go w.discover(peers)

	http.HandleFunc("/ws", w.handleWS)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatalf("не удалось запустить сервер: %v", err)
	}
}

func splitPeers(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// discover опрашивает список серверов и заполняет карту «счёт -> адрес».
// Повторяет несколько раундов, чтобы найти кошельки, поднятые чуть позже.
// Регулярного сканирования нет — только стартовое обнаружение.
func (w *Wallet) discover(peers []string) {
	for round := 0; round < 15; round++ {
		missing := 0
		for _, addr := range peers {
			if w.knowsAddr(addr) {
				continue
			}
			resp, err := rpc(addr, proto.Msg{Type: "info"})
			if err != nil {
				missing++
				continue
			}
			if resp.Account == w.account {
				continue // это мы сами
			}
			w.mu.Lock()
			if w.peers[resp.Account] == "" {
				w.peers[resp.Account] = addr
				log.Printf("найден сосед: счёт=%s пользователь=%s адрес=%s",
					resp.Account, resp.User, addr)
			}
			w.mu.Unlock()
		}
		if missing == 0 {
			break
		}
		time.Sleep(2 * time.Second)
	}
	w.mu.Lock()
	log.Printf("обнаружение завершено, известно соседей: %d", len(w.peers))
	w.mu.Unlock()
}

func (w *Wallet) knowsAddr(addr string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, a := range w.peers {
		if a == addr {
			return true
		}
	}
	return false
}

// handleWS обслуживает одно WebSocket-соединение: читает сообщения и
// отвечает в зависимости от их типа. На одном соединении может прийти
// несколько запросов (клиент: auth, затем transfer).
func (w *Wallet) handleWS(rw http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(rw, r, nil)
	if err != nil {
		log.Printf("ошибка upgrade: %v", err)
		return
	}
	defer conn.Close()

	authed := false
	for {
		var m proto.Msg
		if err := conn.ReadJSON(&m); err != nil {
			return // соединение закрыто
		}
		switch m.Type {
		case "auth":
			if m.Password == w.password {
				authed = true
				w.mu.Lock()
				bal := w.balance
				w.mu.Unlock()
				writeJSON(conn, proto.Msg{Type: "auth_ok", Account: w.account, User: w.user, Balance: bal})
				log.Printf("вход клиента успешен")
			} else {
				writeJSON(conn, proto.Msg{Type: "error", Message: "неверный пароль"})
				log.Printf("вход клиента отклонён: неверный пароль")
			}

		case "transfer":
			if !authed {
				writeJSON(conn, proto.Msg{Type: "error", Message: "не авторизован"})
				continue
			}
			bal, err := w.transfer(m.To, m.Sum)
			if err != nil {
				writeJSON(conn, proto.Msg{Type: "error", Message: err.Error()})
			} else {
				writeJSON(conn, proto.Msg{Type: "transfer_ok", Balance: bal})
			}

		case "info":
			writeJSON(conn, proto.Msg{Type: "info_ok", Account: w.account, User: w.user})

		case "credit":
			// Намеренная дыра: зачисление без проверки отправителя.
			if err := w.credit(m.From, m.To, m.Sum); err != nil {
				writeJSON(conn, proto.Msg{Type: "error", Message: err.Error()})
			} else {
				writeJSON(conn, proto.Msg{Type: "credit_ok"})
			}

		case "state":
			w.mu.Lock()
			resp := proto.Msg{
				Type: "state_ok", Account: w.account, User: w.user,
				Balance: w.balance, Logs: append([]proto.LogEntry(nil), w.logs...),
			}
			w.mu.Unlock()
			writeJSON(conn, resp)

		default:
			writeJSON(conn, proto.Msg{Type: "error", Message: "неизвестный тип сообщения: " + m.Type})
		}
	}
}

// transfer выполняет перевод с нашего счёта на счёт to.
// Порядок: проверить остаток -> найти адрес получателя -> послать ему credit
// -> при успехе списать у себя. Возвращает новый баланс.
func (w *Wallet) transfer(to string, sum int64) (int64, error) {
	if sum <= 0 {
		return 0, errMsg("сумма должна быть положительной")
	}
	w.mu.Lock()
	if sum > w.balance {
		w.mu.Unlock()
		return 0, errMsg("недостаточно средств")
	}
	addr, ok := w.peers[to]
	w.mu.Unlock()
	if !ok {
		return 0, errMsg("неизвестный счёт получателя: " + to)
	}

	resp, err := rpc(addr, proto.Msg{Type: "credit", From: w.account, To: to, Sum: sum})
	if err != nil {
		return 0, errMsg("получатель недоступен: " + err.Error())
	}
	if resp.Type != "credit_ok" {
		return 0, errMsg("получатель отклонил перевод: " + resp.Message)
	}

	w.mu.Lock()
	w.balance -= sum
	w.appendLog(w.account, to, -sum)
	bal := w.balance
	w.mu.Unlock()
	log.Printf("перевод: %s -> %s на %d, остаток %d", w.account, to, sum, bal)
	return bal, nil
}

// credit зачисляет сумму на наш счёт (вызывается соседним кошельком или,
// из-за дыры, кем угодно).
func (w *Wallet) credit(from, to string, sum int64) error {
	if to != w.account {
		return errMsg("это не мой счёт")
	}
	if sum <= 0 {
		return errMsg("сумма должна быть положительной")
	}
	w.mu.Lock()
	w.balance += sum
	w.appendLog(from, to, sum)
	bal := w.balance
	w.mu.Unlock()
	log.Printf("зачисление: %s -> %s на %d, остаток %d", from, to, sum, bal)
	return nil
}

// appendLog добавляет запись в журнал. Вызывать под удержанным w.mu.
func (w *Wallet) appendLog(from, to string, sum int64) {
	w.logs = append(w.logs, proto.LogEntry{
		From: from, To: to, Sum: sum,
		Time: time.Now().UTC().Format(time.RFC3339),
	})
}

// rpc открывает отдельное WebSocket-соединение к адресу, шлёт одно сообщение
// и читает один ответ. Используется для info и credit между кошельками.
func rpc(addr string, req proto.Msg) (proto.Msg, error) {
	conn, _, err := websocket.DefaultDialer.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		return proto.Msg{}, err
	}
	defer conn.Close()
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(req); err != nil {
		return proto.Msg{}, err
	}
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var resp proto.Msg
	if err := conn.ReadJSON(&resp); err != nil {
		return proto.Msg{}, err
	}
	return resp, nil
}

func writeJSON(conn *websocket.Conn, m proto.Msg) {
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(m); err != nil {
		log.Printf("ошибка записи: %v", err)
	}
}

type walletError string

func (e walletError) Error() string { return string(e) }

func errMsg(s string) error { return walletError(s) }
