package GaiaNets

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/security/noise"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"
)

// 创建主机
func createP2PNode(listenPort int, privKey crypto.PrivKey) (host.Host, error) {
	// 创建libp2p主机
	return libp2p.New(
		libp2p.Identity(privKey),
		libp2p.Security(noise.ID, noise.New),
		libp2p.ListenAddrStrings(
			fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", listenPort),
		),
		libp2p.Transport(tcp.NewTCPTransport),
		//libp2p.ConnectionGater(&privateNetworkGater{}),
	)
}

func p2p() {
	// 加载或生成节点密钥
	privKey, err := loadOrCreateKey("./config/node.key")
	if err != nil {
		log.Fatalf("密钥处理失败: %v", err)
	}

	// 将本节点添加到授权列表
	peerID, err := peer.IDFromPrivateKey(privKey)
	if err != nil {
		log.Fatalf("获取节点ID失败: %v", err)
	}
	authorizedPeers.Add(peerID)

	log.Printf("P2P: Get the ID of This Node: %s", peerID)

	// 如果有参数，添加引导节点
	// if len(os.Args) > 1 {
	// 	for _, arg := range os.Args[1:] {
	// 		if arg == "--add-authorized" && len(os.Args) > 2 {
	// 			peerIDStr := os.Args[2]
	// 			peerID, err := peer.Decode(peerIDStr)
	// 			if err != nil {
	// 				log.Fatalf("解析节点ID失败: %v", err)
	// 			}

	// 			peerListMutex.Lock()
	// 			authorizedPeers[peerID] = true
	// 			peerListMutex.Unlock()

	// 			log.Printf("已添加授权节点: %s", peerID)
	// 			os.Exit(0)
	// 		}

	// 		// 添加引导节点
	// 		addr, err := multiaddr.NewMultiaddr(arg)
	// 		if err != nil {
	// 			log.Fatalf("解析多地址失败: %v", err)
	// 		}

	// 		peerInfo, err := peer.AddrInfoFromP2pAddr(addr)
	// 		if err != nil {
	// 			log.Fatalf("解析节点信息失败: %v", err)
	// 		}

	// 		peerListMutex.Lock()
	// 		authorizedPeers[peerInfo.ID] = true
	// 		peerListMutex.Unlock()

	// 		log.Printf("已添加引导节点: %s", peerInfo.ID)
	// 	}
	// }

	// 创建主机
	p2pNode, err := createP2PNode(ConfigGlobal.P2PPort, privKey) // 0表示随机端口
	if err != nil {
		log.Fatalf("Failed to create node: %v", err)
	}

	// 注册监听器
	p2pNode.Network().Notify(&networkNotifier{})
	// 设置流处理器
	p2pNode.SetStreamHandler(protocolID, handleStreamFunc)
	// 启动mDNS服务发现
	if err := setupDiscovery(p2pNode); err != nil {
		log.Fatalf("设置服务发现失败: %v", err)
	}

	// 打印节点信息
	log.Printf("P2P主机ID: %s", p2pNode.ID())
	log.Printf("P2P监听地址:")
	for _, addr := range p2pNode.Addrs() {
		log.Printf("  %s/p2p/%s", addr, p2pNode.ID())
	}

	// 启动定时任务
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go timedTask(ctx, p2pNode)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("收到信号，关闭主机...")
	if err := p2pNode.Close(); err != nil {
		log.Fatalf("关闭主机失败: %v", err)
	}
}
