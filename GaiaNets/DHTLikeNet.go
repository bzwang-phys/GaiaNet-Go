package GaiaNets

import (
	"log"
	"net"
	"strconv"
	"strings"
)

type NetRequest byte

const (
	JoinNet      NetRequest = 0x01
	LeaveNet     NetRequest = 0x02
	NearestNodes NetRequest = 0x03
)

type DHTLikeNet struct {
	node          *Node
	masterNodesIp map[string]string
	neighbours    map[string]string
}

func NewDHTLikeNet(node1 *Node) *DHTLikeNet {
	dht := &DHTLikeNet{
		node:          node1,
		masterNodesIp: ConfigGlobal.MasterNodesIp,
		neighbours:    ConfigGlobal.Neighbours,
	}
	log.Println("DHTLikeNet initialize:", dht)
	return dht
}

func (dht *DHTLikeNet) JoinNet() int {
	if len(dht.masterNodesIp) <= 0 {
		return 1
	}
	for _, serverIP := range dht.masterNodesIp {
		log.Println("joinNet, send to ", serverIP)
		conn, err := net.Dial("tcp", serverIP+":9190")
		if err != nil {
			log.Println(err)
			return 1
		}
		defer conn.Close()
		// conn.Write([]byte{byte(GaiaNet), byte(JoinNet)})
		conn.Write(dht.node.ToBytes())
		remoteNode := new(Node) // (Node) sock.Receive();
		log.Println("master response: ", remoteNode)

		isMyneigh := dht.IsMyNeighbour(remoteNode)
		if isMyneigh {
			dht.JoinMyNeighbourList(remoteNode)
		}
	}
	return 0
}

func (dht *DHTLikeNet) JoinNetResponse(socket net.Conn) {
	remoteNode := new(Node) //(Node) ois.readObject();
	log.Println("A node ask for joining net: ", remoteNode)

	isMyneigh := dht.IsMyNeighbour(remoteNode)
	if isMyneigh {
		dht.JoinMyNeighbourList(remoteNode)
	}
}

func (dht *DHTLikeNet) handle(socket net.Conn) {
	// receive from socket
	// flag := // read integer
	// type := NetRequest(flag)

	// if type == JoinNet {
	// 	dht.JoinNetResponse(socket)
	// } else if type == LeaveNet {
	// } else if type == NearestNodes {
	// }

	socket.Close()
}

func (dht *DHTLikeNet) JoinMyNeighbourList(node *Node) {
}

func (dht *DHTLikeNet) IsMyNeighbour(node *Node) bool {
	return false
}

func (dht *DHTLikeNet) GetMyNearestNodes() string {
	return ""
}

func (dht *DHTLikeNet) distance(node1, node2 *Node) int {
	return 0
}

func (dht *DHTLikeNet) leaveNet() int {
	return 0
}

func (dht *DHTLikeNet) nearest(node *Node) {
}

func (dht *DHTLikeNet) String() string {
	s := "\n"
	s += "\t- Node Name: " + dht.node.nodeName + "\n"
	s += "\t- masterNodesIp: "
	for k, v := range dht.masterNodesIp {
		s += k + " = " + v + ", "
	}
	s += "\n"
	s += "\t- neighbours: "
	for k, v := range dht.neighbours {
		s += k + " = " + v + ", "
	}
	s += "\n"
	return s
}

// / <summary>
// / Parse the ip string 192.168.1.1[:8081], if the port is not specified, the default port is "serverPort".
// / </summary>
// / <param name="ipstr">The string of ip[:port]</param>
// / <returns>IPEndPoint (ip and port)</returns>
func ParseIPStr(ipstr string) *net.TCPAddr {
	ip := "127.0.0.1"
	port := ConfigGlobal.ServerPort
	if portIdx := strings.Index(ipstr, ":"); portIdx != -1 {
		ip = ipstr[:portIdx]
		port, _ = strconv.Atoi(ipstr[portIdx+1:])
	}
	return &net.TCPAddr{IP: net.ParseIP(ip), Port: port}
}

// / <summary> Get the IP from the node name.
// / </summary>
// / <param name="nodename"> node name. </param>
// / <returns> TCPAddr (ip and port)</returns>
func (dht *DHTLikeNet) GetNodeIP(nodename string) *net.TCPAddr {
	if strings.EqualFold(nodename, dht.node.nodeName) {
		return ParseIPStr("127.0.0.1:" + strconv.Itoa(ConfigGlobal.ServerPort))
	} else if ip, ok := dht.masterNodesIp[nodename]; ok {
		return ParseIPStr(ip)
	} else if ip, ok := dht.neighbours[nodename]; ok {
		return ParseIPStr(ip)
	}
	return nil
}
