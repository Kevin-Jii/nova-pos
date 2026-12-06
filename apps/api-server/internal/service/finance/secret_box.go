package finance

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// SecretBox 用 AES-256-GCM 加密短小的敏感配置（如租户的微信支付 APIv3 密钥）。
// 密文格式为 base64(nonce || ciphertext)，主密钥来自环境变量 NOVA_PAY_SECRET_KEY，
// 不落库、不写日志；密钥轮换时需用新主密钥重新保存各租户配置。
type SecretBox struct {
	gcm cipher.AEAD
}

// NewSecretBox 用 32 字节主密钥构造加密器。
func NewSecretBox(key []byte) (*SecretBox, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("支付配置加密主密钥必须为 32 字节，当前 %d 字节", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("初始化 AES 加密器：%w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("初始化 GCM 模式：%w", err)
	}
	return &SecretBox{gcm: gcm}, nil
}

// Encrypt 加密明文并返回 base64 密文。
func (b *SecretBox) Encrypt(plain string) (string, error) {
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成加密随机数：%w", err)
	}
	sealed := b.gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt 解密 Encrypt 产生的 base64 密文。
func (b *SecretBox) Decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("密文不是合法的 base64：%w", err)
	}
	nonceSize := b.gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("密文长度不足")
	}
	plain, err := b.gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", fmt.Errorf("解密失败（主密钥不匹配或密文已损坏）：%w", err)
	}
	return string(plain), nil
}
