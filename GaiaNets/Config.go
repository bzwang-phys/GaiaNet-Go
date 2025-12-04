package GaiaNets

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/libp2p/go-libp2p/core/crypto"
)

type Config struct {
	NodeName      string            `json:"nodeName"`
	RelayNode     string            `json:"relayNode"`
	ServerPort    int               `json:"serverPort"`
	ShellPort     int               `json:"shellPort"`
	P2PPort       int               `json:"p2pPort"`
	EncryptType   string            `json:"encryptType"`
	Password      string            `json:"password"`
	MasterNodesIp map[string]string `json:"masterNodesIp"`
	Neighbours    map[string]string `json:"neighbours"`
	WorkDir       string
}

func (c *Config) ToString() string {
	return fmt.Sprintf("Config{nodeName=%s, relayDest=%s, serverPort=%d,\n encryptType=%s,\n masterNodesIp=%v,\n neighbours=%v}",
		c.NodeName, c.RelayNode, c.ServerPort, c.EncryptType, c.MasterNodesIp, c.Neighbours)
}

func (config *Config) ReadConfig(path string) {
	configFile, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read configuration file: %v\n", err)
	}
	err = json.Unmarshal(configFile, config)
	if err != nil {
		log.Fatalf("Failed to parse configuration file: %v\n", err)
	}
	log.Printf("Get configuration: %s\n", config.ToString())
}

// 加载或生成节点密钥
func loadOrCreateKey(keyFile string) (crypto.PrivKey, error) {
	var privKey crypto.PrivKey

	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		// 生成新密钥
		privKey, _, err = crypto.GenerateKeyPairWithReader(crypto.RSA, 2048, rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("P2P Initialize the Key: 生成密钥失败: %v", err)
		}

		// 保存密钥
		keyBytes, err := crypto.MarshalPrivateKey(privKey)
		if err != nil {
			return nil, fmt.Errorf("P2P Initialize the Key: 序列化密钥失败: %v", err)
		}

		if err := os.WriteFile(keyFile, keyBytes, 0600); err != nil {
			return nil, fmt.Errorf("P2P Initialize the Key: 保存密钥失败: %v", err)
		}

		log.Println("P2P Initialize the Key: 已生成并保存新密钥")
	} else {
		// 加载现有密钥
		keyBytes, err := os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("P2P Initialize the Key: 读取密钥失败: %v", err)
		}

		privKey, err = crypto.UnmarshalPrivateKey(keyBytes)
		if err != nil {
			return nil, fmt.Errorf("P2P Initialize the Key: 解析密钥失败: %v", err)
		}

		log.Println("P2P Initialize the Key: 已加载现有密钥")
	}

	return privKey, nil
}
