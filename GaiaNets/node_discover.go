package GaiaNets

import (
	"context"
	"log"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
)

// This Structure is for mDNS notification service
type DiscoveryService struct {
	host host.Host
}

// 实现mdns的接口
func (s *DiscoveryService) HandlePeerFound(pi peer.AddrInfo) {
	if authorizedPeers.Contains(pi.ID) {
		return
	}
	authorizedPeers.Add(pi.ID)
	log.Printf("Find a New Node: %s", pi.ID)

	// 将节点地址添加到peerstore
	// s.host.Peerstore().AddAddrs(pi.ID, pi.Addrs, peerstore.PermanentAddrTTL)

	// 尝试连接
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.host.Connect(ctx, pi); err != nil {
			log.Printf("连接节点 %s 失败: %v", pi.ID, err)
			return
		}

		log.Printf("成功连接到节点: %s", pi.ID)
	}()
}

// 初始化mDNS服务
func setupDiscovery(h host.Host) error {
	// 创建并启动mDNS服务
	service := &DiscoveryService{
		host: h,
	}
	return mdns.NewMdnsService(h, networkName, service).Start()
}
