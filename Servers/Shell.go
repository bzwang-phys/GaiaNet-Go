package Servers

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/peterh/liner"
)

type CommandParse struct {
	TCP    bool
	To     *net.IP
	Port   int
	CmdStr string
}

func NewCommandParse() *CommandParse {
	// 可根据实际需求修改默认端口和地址
	addr, _ := net.ResolveUDPAddr("udp", "127.0.0.1:9091")
	return &CommandParse{TCP: false, To: &addr.IP, Port: addr.Port}
}

func cmdhelp() {
	fmt.Println("\t- Command format: to 192.168.X.X cmd")
	fmt.Println("\t- Command format: tcp 192.168.X.X cmd")
}

func cmderror() {
	fmt.Println("The command format is not correct, please check the command format")
	cmdhelp()
}

type Shell struct {
	shellPort int
	udpServer *UdpServer
}

func NewShell(port int, secretKey string) *Shell {
	return &Shell{
		shellPort: port,
		udpServer: NewUdpServer(port, secretKey),
	}
}

func (sh *Shell) GetCmdFromKey() {
	line := liner.NewLiner()
	defer line.Close()

	line.SetCtrlCAborts(true)

	//============== Set Liner ====================
	var history []string
	if f, err := os.Open(".command_history"); err == nil {
		line.ReadHistory(f)
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			history = append(history, scanner.Text())
		}
		f.Close()
	}
	line.SetCompleter(func(line string) (c []string) {
		for _, cmd := range history {
			if strings.HasPrefix(cmd, line) {
				c = append(c, cmd)
			}
		}
		return
	})
	//============== End Set Liner ====================

	for {
		cmdStr, err := line.Prompt("GaiaNet :> ")
		if err != nil {
			if err == liner.ErrPromptAborted {
				break
			}
			log.Fatalf("failed to read line: %v", err)
		}
		cmdStr = strings.TrimSpace(cmdStr)
		if cmdStr != "" {
			line.AppendHistory(cmdStr) // Save command history in memory, not to file, would be saved later.
			history = append(history, cmdStr)
			cmdParse, err := sh.parseCMD(cmdStr)
			if (err == nil) && (!cmdParse.TCP) { // send UDP command and get response
				udpAddr := &net.UDPAddr{IP: *cmdParse.To, Port: cmdParse.Port}
				sh.udpServer.SendCMD(cmdParse.CmdStr, udpAddr)
				sh.getResp()
			} else if (err == nil) && (cmdParse.TCP) {

			} else {
				log.Println(err)
			}
		}
	}

	// Save command history to a file (optional)
	if f, err := os.Create(".command_history"); err == nil {
		line.WriteHistory(f)
		f.Close()
	}
}

func (sh *Shell) parseCMD(cmd string) (*CommandParse, error) {
	cmdParse := NewCommandParse()
	cmdList := strings.Fields(cmd)

	if len(cmdList) < 2 {
		cmderror()
		return nil, fmt.Errorf("command format error")
	}

	ip := net.ParseIP(cmdList[1])
	if ip == nil {
		cmdhelp()
		return nil, fmt.Errorf("IP cannot be parsed correctly")
	}
	cmdParse.To = &ip

	switch cmdList[0] {
	case "to":
		cmdParse.CmdStr = strings.Join(cmdList[2:], " ")
	case "tcp":
		cmdParse.TCP = true
		cmdParse.CmdStr = strings.Join(cmdList[2:], " ")
	default:
		cmderror()
		return nil, fmt.Errorf("command format error")
	}

	return cmdParse, nil
}

func (sh *Shell) getResp() {
	buf := make([]byte, 65535)
	sh.udpServer.Server.SetReadDeadline(time.Now().Add(60 * time.Second))
	n, _, err := sh.udpServer.Server.ReadFromUDP(buf)
	if err != nil {
		log.Println("Error receiving UDP response:", err)
	} else {
		response := string(buf[:n])
		fmt.Println("Command Response:")
		fmt.Println(response)
	}
}
