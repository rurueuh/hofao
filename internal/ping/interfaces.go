package ping

type Pinger interface {
	GetPingStatus() string
}
