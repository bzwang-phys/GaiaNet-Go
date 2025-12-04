package GaiaNets

import (
	"net"
	"time"

	"github.com/bzwang-phys/GaiaNetGo/Monitor"
	"github.com/bzwang-phys/GaiaNetGo/Servers"
)

type DaemonServer struct {
	portServer int
	portRelay  int
	server     *Servers.MultiThreadServer
	udpServer  *Servers.UdpServer
	net        *Net
	// relayListener *LocalRelayListener
}

func (d *DaemonServer) Run(stype string, confPath string) {
	if stype == "server" {
		d.net = NewNet(confPath)
		d.portServer = ConfigGlobal.ServerPort
		d.portRelay = d.portServer + 1
		d.udpServer = Servers.NewUdpServer(d.portServer, ConfigGlobal.Password)
		go d.udpServer.Run()

		MonitorSys(d.udpServer)

		d.server = Servers.NewMultiThreadServer(d.portServer)
		d.server.ServerRun()

		// d.relayListener = NewLocalRelayListener(d.portRelay)
		// go d.relayListener.serverRun()
	} else if stype == "shell" {
		d.net = NewNet(confPath)
		sh := Servers.NewShell(ConfigGlobal.ShellPort, ConfigGlobal.Password)
		sh.GetCmdFromKey()
	} else if stype == "test" {
		p2p()
	}

}

func MonitorSys(udpServer *Servers.UdpServer) {
	ticker := time.NewTicker(120 * time.Minute)
	defer ticker.Stop()
	for {
		sysStatus := Monitor.MonitorSystem()
		UDPto := &net.UDPAddr{IP: net.ParseIP("10.147.20.28"), Port: udpServer.Port}
		udpServer.SendMessage(sysStatus, UDPto)
		<-ticker.C
	}
}

// ...existing code...
// func (s *MultiThreadServer) handleUDPMessage(msg string, messenger Common.Messenger) {
// 	switch msg {
// 	case "monitor start":
// 		MonitorControl.StartMonitorControl(messenger)
// 	case "monitor stop":
// 		MonitorControl.StopMonitorControl()
// 	// ... other cases ...
// 	default:
// 		// handle other messages
// 	}
// }
