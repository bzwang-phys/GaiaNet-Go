package Monitor

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/mem"
	gnet "github.com/shirou/gopsutil/net"
)

// 全局变量记录上次测量的网络累计数据
var (
	lastNetSent uint64 = 0
	lastNetRecv uint64 = 0
)

func MonitorSystem() string {
	cpuUsage := getCPUUsage()
	memUsage := getMemoryUsage()
	diskUsage := getDiskUsage()
	// netSpeed := getNetworkSpeed() // instantaneous speed over 1 second

	// 调用封装好的函数计算累计数据差值（以MB为单位）
	diffSentMB, diffRecvMB := getNetworkDelta()

	status := fmt.Sprintf("CPU: %s, Memory: %s, Disk: %s, Data Sent: %.2f MB, Data Recv: %.2f MB",
		cpuUsage, memUsage, diskUsage, diffSentMB, diffRecvMB)
	return status
}

func getCPUUsage() string {
	percents, err := cpu.Percent(time.Second, false)
	if err != nil || len(percents) == 0 {
		return "CPU usage unavailable"
	}
	return fmt.Sprintf("%.2f%%", percents[0])
}

func getMemoryUsage() string {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return "Memory usage unavailable"
	}
	// Return used memory percentage
	return fmt.Sprintf("%.2f%%", vmStat.UsedPercent)
}

func getDiskUsage() string {
	usageStat, err := disk.Usage("/")
	if err != nil {
		return "Disk usage unavailable"
	}
	return fmt.Sprintf("%.2f%%", usageStat.UsedPercent)
}

func getNetworkSpeed() string {
	// Measure network I/O over 1 second
	counters1, err := gnet.IOCounters(false)
	if err != nil || len(counters1) == 0 {
		return "Network speed unavailable"
	}
	time.Sleep(1 * time.Second)
	counters2, err := gnet.IOCounters(false)
	if err != nil || len(counters2) == 0 {
		return "Network speed unavailable"
	}
	sentBytes := counters2[0].BytesSent - counters1[0].BytesSent
	recvBytes := counters2[0].BytesRecv - counters1[0].BytesRecv
	// Convert from bytes per second to kilobytes per second
	return fmt.Sprintf("Sent: %.2f KB/s, Recv: %.2f KB/s", float64(sentBytes)/1024, float64(recvBytes)/1024)
}

func getNetworkDelta() (float64, float64) {
	// 获取当前累计网络数据
	counters, err := gnet.IOCounters(false)
	var cumulativeSent, cumulativeRecv uint64 = 0, 0
	if err == nil && len(counters) > 0 {
		cumulativeSent = counters[0].BytesSent
		cumulativeRecv = counters[0].BytesRecv
	}
	var diffSent, diffRecv uint64
	if lastNetSent == 0 && lastNetRecv == 0 {
		// 第一次执行时无上次数据
		diffSent = 0
		diffRecv = 0
	} else {
		diffSent = cumulativeSent - lastNetSent
		diffRecv = cumulativeRecv - lastNetRecv
	}
	// 更新全局变量以便下次比较
	lastNetSent = cumulativeSent
	lastNetRecv = cumulativeRecv

	// Convert bytes to MB (1 MB = 1024^2 bytes)
	diffSentMB := float64(diffSent) / (1024 * 1024)
	diffRecvMB := float64(diffRecv) / (1024 * 1024)
	return diffSentMB, diffRecvMB
}

