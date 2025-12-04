package Servers

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bzwang-phys/GaiaNetGo/Commander"
	"github.com/bzwang-phys/GaiaNetGo/Security"
)

type UdpServer struct {
	Port      int
	secretKey string
	addr      net.UDPAddr
	Server    *net.UDPConn
	workDir   string
}

func NewUdpServer(port int, password string) *UdpServer {
	addr := net.UDPAddr{Port: port, IP: net.ParseIP("0.0.0.0")}
	serv, err := net.ListenUDP("udp", &addr)
	if err != nil {
		log.Fatal(err)
	}
	workDir, _ := os.Executable()
	workDir = filepath.Dir(workDir)

	server := &UdpServer{Port: port, secretKey: password, addr: addr, Server: serv, workDir: workDir}
	server.logMessage(fmt.Sprintf("UDP server has started at: %d", port))
	return server
}

func (s *UdpServer) writeFile(str string) {
	filePath := filepath.Join(s.workDir, "logs", "udp_server.log")
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	if _, err := file.WriteString(str + "\n"); err != nil {
		log.Println("Error writing to file:", err)
	}
}

func (s *UdpServer) logMessage(message string) {
	filePath := filepath.Join(s.workDir, "logs", "server.log")
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("Error opening log file:", err)
		return
	}
	defer file.Close()

	log.SetOutput(file)
	log.Println(message)
}

func (s *UdpServer) Run() {
	buf := make([]byte, 10240)
	for {
		n, clientAddr, err := s.Server.ReadFromUDP(buf)
		clientInfo := fmt.Sprintf("%s:%d", clientAddr.IP.String(), clientAddr.Port)
		if (err != nil) || (n < 1) || (!Security.IsAllowedIP(clientAddr.IP.String())) {
			s.logMessage(fmt.Sprintf("Error from: %s at receiving UDP message", clientInfo))
			continue // Log the error and continue to the next iteration
		}

		netType := NetType(buf[0])
		data := string(buf[1:n]) // 剩下的是正文
		dataReceive := Security.GetHmacFromPacket(data, s.secretKey)
		if strings.Contains(dataReceive, "Invalid") { //如果验证失败，返回的字符串会包含"Invalid"字符，跳过这个包
			s.logMessage(fmt.Sprintf("Error verifying HMAC with data: %s, dropped packet from %s", data, clientAddr))
			continue
		}

		timeNow := time.Now().Format("2006-01-02 15:04:05")
		switch netType {
		case Command:
			s.logMessage(fmt.Sprintf("Time: %s, From: %s, Command: %s", timeNow, clientInfo, dataReceive))
			cmh := Commander.NewCMDHandler(s.Port)
			resp := cmh.Handle(dataReceive)
			s.ReturnResp(resp, clientAddr)
		case CommandResponse:
			println(fmt.Sprintf("From: %s: %s ", clientInfo, dataReceive))
			s.writeFile(fmt.Sprintf("Time: %s, Command response: %s", timeNow, dataReceive))
		case Message:
			s.writeFile(fmt.Sprintf("Time: %s, From: %s  Data: %s", timeNow, clientInfo, dataReceive))
		default:
			s.writeFile(fmt.Sprintf("Received unknown type from %s: %s", clientAddr, dataReceive))
		}

	}
}

func (s *UdpServer) SendMessage(message string, udpTo *net.UDPAddr) {
	// randomly select a port to send the message, don't use the server's listening port(9091)
	conn, err := net.DialUDP("udp", nil, udpTo)
	if err != nil {
		s.logMessage("Error dialing UDP: " + err.Error())
		return
	}
	defer conn.Close()

	message_sig := Security.SigWithHmac(message, s.secretKey) // Sign the message with HMAC
	data := append([]byte{byte(Message)}, []byte(message_sig)...)
	_, err = conn.Write(data)
	if err != nil {
		s.logMessage("Error sending UDP message: " + err.Error())
	} else {
		s.logMessage(fmt.Sprintf("Sent message to %s:%d: %s", udpTo.IP, udpTo.Port, message))
	}
}
func (s *UdpServer) SendCMD(cmdStr string, udpTo *net.UDPAddr) error {
	cmdStr = Security.SigWithHmac(cmdStr, s.secretKey) // Sign the command with HMAC
	data := append([]byte{byte(Command)}, []byte(cmdStr)...)
	_, err := s.Server.WriteToUDP(data, udpTo)
	if err != nil {
		return fmt.Errorf("failed to send UDP command: %v", err)
	}

	log.Println("Sent UDP command to:", udpTo.String(), "Cmd:", cmdStr)
	return nil
}

func (s *UdpServer) ReturnResp(resp string, udpTo *net.UDPAddr) {
	data := []byte(resp)
	if len(data) > 65507 {
		data = data[:65507] // UDP packet size limit
		s.logMessage("Response too long, truncated to 65507 bytes")
	}
	s.Server.WriteToUDP(data, udpTo)
	s.logMessage(fmt.Sprintf("Send back %s the response: %s", udpTo, string(data)))
}
