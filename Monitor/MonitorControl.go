package Monitor

// import (
// 	"fmt"
// 	"sync"
// 	"time"

// 	"github.com/bzwang-phys/GaiaNetGo/Common"
// )

// // Global variables to maintain monitor state.
// var (
// 	monitorStopChan chan struct{}
// 	monitorRunning  bool
// 	mu              sync.Mutex
// )

// // StartMonitorControl starts the periodic execution of MonitorSystem()
// // It sends the status via the provided Messenger to port 9091.
// func StartMonitorControl(messenger Common.Messenger) {
// 	mu.Lock()
// 	defer mu.Unlock()
// 	if monitorRunning {
// 		fmt.Println("Monitor is already running")
// 		return
// 	}
// 	monitorStopChan = make(chan struct{})
// 	monitorRunning = true
// 	go func() {
// 		ticker := time.NewTicker(1 * time.Minute)
// 		defer ticker.Stop()
// 		for {
// 			select {
// 			case <-ticker.C:
// 				sysStatus := MonitorSystem()
// 				messenger.SendMessage(sysStatus, "127.0.0.1", 9091)
// 			case <-monitorStopChan:
// 				return
// 			}
// 		}
// 	}()
// 	fmt.Println("Monitor started.")
// }

// // StopMonitorControl stops the periodic monitor execution.
// func StopMonitorControl() {
// 	mu.Lock()
// 	defer mu.Unlock()
// 	if !monitorRunning {
// 		fmt.Println("Monitor is not running.")
// 		return
// 	}
// 	close(monitorStopChan)
// 	monitorRunning = false
// 	fmt.Println("Monitor stopped.")
// }
