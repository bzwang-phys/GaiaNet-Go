package GaiaNets

var ConfigGlobal Config

type Net struct {
	net  DHTLikeNet
	node Node
}

func NewNet(conf_path string) *Net {
	ConfigGlobal.ReadConfig(conf_path)
	node := NewNode("local")
	net := NewDHTLikeNet(node)
	return &Net{
		net:  *net,
		node: *node,
	}
}
