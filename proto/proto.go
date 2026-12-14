// Package proto — формат сообщений протокола. Вся связь по WebSocket,
// тело сообщения — один JSON-объект Msg, вид задаётся полем Type.
package proto

// LogEntry — запись журнала транзакций (живёт в памяти сессии).
type LogEntry struct {
	From string `json:"from"`
	To   string `json:"to"`
	Time string `json:"timestamp"`
	Sum  int64  `json:"sum"` // для списания со своего счёта — со знаком минус
}

// Msg — сообщение протокола; в каждом заполнена лишь часть полей.
//
//	auth{password} / transfer{to,sum}            клиент → кошелёк
//	auth_ok{account,user,balance} / transfer_ok{balance} / error{message}
//	info{} / info_ok{account,user}               обнаружение соседей
//	credit{from,to,sum} / credit_ok              зачисление получателю
//	state{} / state_ok{account,user,balance,logs}  запрос дашборда
type Msg struct {
	Type     string     `json:"type"`
	Password string     `json:"password,omitempty"`
	From     string     `json:"from,omitempty"`
	To       string     `json:"to,omitempty"`
	Sum      int64      `json:"sum,omitempty"`
	Account  string     `json:"account,omitempty"`
	User     string     `json:"user,omitempty"`
	Balance  int64      `json:"balance,omitempty"`
	Message  string     `json:"message,omitempty"`
	Logs     []LogEntry `json:"logs,omitempty"`
}
