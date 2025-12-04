package Commander

import (
	"net"
	"os/exec"
	"runtime"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type CMDHandler struct {
	Port int
	Conn *net.UDPConn
}

func NewCMDHandler(port int, conn ...*net.UDPConn) *CMDHandler {
	var c *net.UDPConn
	if len(conn) > 0 {
		c = conn[0]
	}
	return &CMDHandler{Port: port, Conn: c}
}

func (ch *CMDHandler) Handle(cmd string) string {
	if strings.TrimSpace(cmd) == "" {
		return "Empty command"
	}

	var out []byte
	var err error
	if runtime.GOOS == "windows" {
		// fmt.Printf("Executing: powershell -Command \"%s\"\n", cmd) // 调试日志
		out, _ = exec.Command("powershell", "-Command", cmd).CombinedOutput()
		decoder := simplifiedchinese.GBK.NewDecoder()
		out, _, err = transform.Bytes(decoder, out)
	} else {
		out, err = exec.Command("/bin/sh", "-c", cmd).CombinedOutput()
	}
	if err != nil {
		return err.Error() + ": " + string(out)
	}
	return string(out)
}
