package GaiaNets

import (
	"context"
	"log"
	"time"

	"github.com/libp2p/go-libp2p/core/control"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

// 配置常量
const (
	networkName       = "GaiaNet-Network"                       // 网络标识
	networkSecret     = "kyygjihgwx9kD8$NmKAP*#NBC6vc%$#bnigvj" // 网络密钥
	protocolID        = "/GaiaNet/1.0"                          // 协议ID
	discoveryInterval = 30 * time.Second                        // 发现间隔
)

// 网络状态变化通知
type networkNotifier struct{}

func (n *networkNotifier) Connected(net network.Network, conn network.Conn) {
	log.Printf("新连接: %s", conn.RemotePeer())
}
func (n *networkNotifier) Disconnected(net network.Network, conn network.Conn) {
	log.Printf("连接断开: %s", conn.RemotePeer())
}
func (n *networkNotifier) Listen(net network.Network, addr multiaddr.Multiaddr) {
	// 本地开始监听地址（可忽略或记录日志）
}
func (n *networkNotifier) ListenClose(net network.Network, addr multiaddr.Multiaddr) {
	// 本地停止监听地址（可忽略或记录日志）
}
func (n *networkNotifier) OpenedStream(net network.Network, stream network.Stream) {
	// 新流打开（可忽略或记录日志）
}
func (n *networkNotifier) ClosedStream(net network.Network, stream network.Stream) {
	// 流关闭（可忽略或记录日志）
}

// 流处理器
func handleStreamFunc(s network.Stream) {
	defer s.Close()

	remotePeer := s.Conn().RemotePeer()
	log.Printf("收到来自 %s 的消息", remotePeer)

	// 读取数据
	// buf := make([]byte, 1024)
	// n, err := s.Read(buf)
	// if err != nil {
	// 	log.Printf("读取错误: %v", err)
	// 	return
	// }

	// log.Printf("收到消息: %s", string(buf[:n]))

	// 回复消息
	// if _, err := s.Write([]byte("Hello back from " + s.Conn().LocalPeer().String())); err != nil {
	// 	log.Printf("写入错误: %v", err)
	// }
}

// 私有网络连接门控
type privateNetworkGater struct{}

func (g *privateNetworkGater) InterceptPeerDial(p peer.ID) bool {
	return isPeerAuthorized(p)
}
func (g *privateNetworkGater) InterceptAddrDial(p peer.ID, addr multiaddr.Multiaddr) bool {
	return true
}
func (g *privateNetworkGater) InterceptAccept(addr network.ConnMultiaddrs) bool {
	remotePeer, err := peer.IDFromP2PAddr(addr.RemoteMultiaddr())
	if err != nil {
		return false
	}
	return isPeerAuthorized(remotePeer)
}
func (g *privateNetworkGater) InterceptSecured(dir network.Direction, p peer.ID, addr network.ConnMultiaddrs) bool {
	return isPeerAuthorized(p)
}
func (g *privateNetworkGater) InterceptUpgraded(conn network.Conn) (bool, control.DisconnectReason) {
	return true, control.DisconnectReason(0) // 允许连接，无断开原因
}

// 检查节点是否授权
func isPeerAuthorized(p peer.ID) bool {
	return authorizedPeers.Contains(p)
}

// 定期执行自定义任务
func timedTask(ctx context.Context, h host.Host) {
	ticker := time.NewTicker(discoveryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			peers := h.Network().Peers()
			log.Println("Connected peers", peers)
			// if len(peers) == 0 {
			// 	continue
			// }

			// for _, p := range peers {
			// 	if p == h.ID() {
			// 		continue
			// 	}

			// 	// 打开流
			// 	s, err := h.NewStream(ctx, p, protocolID)
			// 	if err != nil {
			// 		log.Printf("打开与 %s 的流失败: %v", p, err)
			// 		continue
			// 	}

			// 	// 发送消息
			// 	msg := fmt.Sprintf("Hello from %s at %s", h.ID(), time.Now().Format(time.RFC3339))
			// 	if _, err := s.Write([]byte(msg)); err != nil {
			// 		log.Printf("发送消息给 %s 失败: %v", p, err)
			// 		s.Reset()
			// 		continue
			// 	}

			// 	log.Printf("已发送消息给 %s", p)
			// 	s.Close()
			// }
		}
	}
}
