package Commander

type NetType byte

const (
	Others NetType = iota
	Command
	File
	GaiaNet
	Relay
	Message
	ReverseProxy
)
