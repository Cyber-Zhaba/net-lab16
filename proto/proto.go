// Package proto — формат сообщений протокола системы кошельков.
//
// Вся связь (клиент ↔ кошелёк, кошелёк ↔ кошелёк, дашборд ↔ кошелёк) идёт
// по WebSocket; тело каждого сообщения — один JSON-объект структуры Msg.
// Поле Type задаёт вид сообщения, остальные поля заполняются по смыслу.
package proto

// LogEntry — одна запись журнала транзакций кошелька.
// Журнал живёт только в памяти текущей сессии и в файл не пишется.
type LogEntry struct {
	From string `json:"from"`      // счёт отправителя
	To   string `json:"to"`        // счёт получателя
	Time string `json:"timestamp"` // момент операции, RFC3339 (UTC)
	Sum  int64  `json:"sum"`       // сумма; для списания со своего счёта — со знаком минус
}

// Msg — единое сообщение протокола. В каждом конкретном сообщении заполнена
// лишь часть полей, какая именно — определяет Type.
//
// Виды сообщений:
//
//	Клиент → кошелёк:
//	  {type:"auth",     password}              → auth_ok | error
//	  {type:"transfer", to, sum}               → transfer_ok | error
//	Кошелёк → клиент:
//	  {type:"auth_ok",     account, user, balance}
//	  {type:"transfer_ok", balance}
//	  {type:"error",       message}
//	Кошелёк → кошелёк:
//	  {type:"info"}                            → info_ok (для обнаружения соседей)
//	  {type:"info_ok", account, user}
//	  {type:"credit",  from, to, sum}          → credit_ok | error (зачисление получателю)
//	  {type:"credit_ok"}
//	Дашборд → кошелёк:
//	  {type:"state"}                           → state_ok (баланс и журнал)
//	  {type:"state_ok", account, user, balance, logs}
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
