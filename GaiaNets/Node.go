package GaiaNets

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

type Node struct {
	uid      int
	gid      int
	macArray []string
	outerIp  string
	ipv4     []net.IP
	ipv6     []net.IP
	nodeName string
	hostName string
	osName   string
}

func NewNode(s string) *Node {
	node := &Node{}
	if s == "local" {
		node.GetIPAndHost()
		node.GetMacArray()
		node.osName = fmt.Sprint(os.Getenv("OS"))
		node.uid = GetUid()
		node.gid = GetGid()
		node.nodeName = ConfigGlobal.NodeName
		log.Println("Node initialize: ", node.ToString())
	} else {
		node.BuildFromTxt(s)
	}
	return node
}

func (n *Node) GetMacArray() {
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Println(err)
		return
	}

	for _, intf := range interfaces {
		if (intf.Flags&net.FlagLoopback) == 0 && !strings.Contains(intf.Name, "docker") && !strings.Contains(intf.Name, "vm") {
			n.macArray = append(n.macArray, intf.HardwareAddr.String())
		}
	}

	if len(n.macArray) == 0 {
		log.Println("The MAC address cannot be null")
	}
}

func (n *Node) GetIPAndHost() {
	hostName, err := os.Hostname()
	if err != nil {
		log.Println(err)
	}
	n.hostName = hostName

	ipAddresses, err := net.LookupIP(hostName)
	if err != nil {
		log.Println(err)
	}

	for _, ip := range ipAddresses {
		if ip.To4() != nil {
			n.ipv4 = append(n.ipv4, ip)
		} else if ip.To16() != nil {
			n.ipv6 = append(n.ipv6, ip)
		}
	}
}

func GetUid() int {
	// Implement GetUid logic here
	return 0
}

func GetGid() int {
	return 0
}

func (n *Node) GetInfo() string {
	s := "\n"
	s += "\t- NodeName: " + n.nodeName + "\n"
	s += "\t- Uid: " + fmt.Sprint(n.uid) + "\n"
	s += "\t- Gid: " + fmt.Sprint(n.gid) + "\n"
	s += "\t- Mac: " + strings.Join(n.macArray, ", ") + "\n"
	s += "\t- HostName: " + n.hostName + "\n"
	s += "\t- IP4Addr: " + strings.Join(toStringSlice(n.ipv4), ", ") + "\n"
	s += "\t- IP6Addr: " + strings.Join(toStringSlice(n.ipv6), ", ") + "\n"
	s += "\t- OuterIP: " + n.outerIp + "\n"
	s += "\t- osName: " + n.osName + "\n"
	return s
}

func (n *Node) ToString() string {
	return n.GetInfo()
}

func (n *Node) ToTxtForm() string {
	res := fmt.Sprintf("%d  %s  %s\n", n.uid, n.nodeName, n.outerIp)
	return res
}

func (n *Node) BuildFromTxt(txt string) {
	// Implement BuildFromTxt logic here
}

func (n *Node) ToBytes() []byte {
	return make([]byte, 10)
}

func toStringSlice(ips []net.IP) []string {
	var strSlice []string
	for _, ip := range ips {
		strSlice = append(strSlice, ip.String())
	}
	return strSlice
}
