package GaiaNets

import (
	"sync"

	"github.com/libp2p/go-libp2p/core/peer"
)

type AuthorizedPeerList struct {
	peers map[peer.ID]bool
	mutex sync.RWMutex // 读写锁（读多写少时性能更好）
}

func (l *AuthorizedPeerList) Add(p peer.ID) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.peers[p] = true
}

func (l *AuthorizedPeerList) Contains(p peer.ID) bool {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.peers[p]
}

// 全局初始化
var authorizedPeers = &AuthorizedPeerList{
	peers: make(map[peer.ID]bool),
}
