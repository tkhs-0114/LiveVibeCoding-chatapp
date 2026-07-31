package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"sync"
)

// ipHashSecret はIPアドレスのハッシュ化に用いるペッパー。IP_HASH_SECRET未設定時は既定値で動作する
var (
	ipHashSecret     []byte
	ipHashSecretOnce sync.Once
)

func getIPHashSecret() []byte {
	ipHashSecretOnce.Do(func() {
		secret := os.Getenv("IP_HASH_SECRET")
		if secret == "" {
			log.Println("warning: IP_HASH_SECRET is not set; using an insecure default. Set IP_HASH_SECRET in production.")
			secret = "insecure-default-ip-hash-secret"
		}
		ipHashSecret = []byte(secret)
	})
	return ipHashSecret
}

// HashIP はIPアドレスをHMAC-SHA256でハッシュ化する
// SHA-256は多数アクセス時にも十分高速で、bcrypt等の低速アルゴリズムより計算コストが低い
func HashIP(ip string) string {
	mac := hmac.New(sha256.New, getIPHashSecret())
	mac.Write([]byte(ip))
	return hex.EncodeToString(mac.Sum(nil))
}
