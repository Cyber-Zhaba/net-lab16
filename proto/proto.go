package proto

type LogEntry struct {
	From string `json:"from"`
	To   string `json:"to"`
	Time string `json:"timestamp"`
	Sum  int64  `json:"sum"`
}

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
