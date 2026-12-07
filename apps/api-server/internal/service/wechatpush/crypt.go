// Package wechatpush 实现微信消息推送的接收端（小程序与公众号共用同一套机制）：
// URL 验证签名、安全模式 AES-256-CBC 加解密、明文/兼容模式、XML 与 JSON 双格式、
// 重复推送去重与事件分发。协议见微信开放文档「消息推送」。
package wechatpush

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// AppConfig 是单个微信应用（小程序或公众号）的消息推送配置。
// Token 与 EncodingAESKey 必须与微信后台「消息推送配置」中填写的一致。
type AppConfig struct {
	AppID          string
	Token          string
	EncodingAESKey string
}

// Configured 判断推送配置是否齐全；未配置时对应推送地址不注册。
func (c AppConfig) Configured() bool {
	return strings.TrimSpace(c.AppID) != "" && strings.TrimSpace(c.Token) != "" && strings.TrimSpace(c.EncodingAESKey) != ""
}

// Signature 把参数字典序排序后拼接做 sha1，返回十六进制签名（微信验签算法）。
func Signature(parts ...string) string {
	sorted := append([]string(nil), parts...)
	sort.Strings(sorted)
	sum := sha1.Sum([]byte(strings.Join(sorted, "")))
	return hex.EncodeToString(sum[:])
}

// VerifySignature 常量时间比较签名是否匹配。
func VerifySignature(expected string, parts ...string) bool {
	actual := Signature(parts...)
	return subtle.ConstantTimeCompare([]byte(actual), []byte(strings.ToLower(strings.TrimSpace(expected)))) == 1
}

// Cryptor 是单个应用的消息加解密器（EncodingAESKey → 32 字节 AES 密钥）。
type Cryptor struct {
	appID string
	token string
	key   []byte
}

// NewCryptor 校验并构造加解密器：EncodingAESKey 必须为 43 个字符。
func NewCryptor(cfg AppConfig) (*Cryptor, error) {
	aesKey := strings.TrimSpace(cfg.EncodingAESKey)
	if len(aesKey) != 43 {
		return nil, fmt.Errorf("EncodingAESKey 长度必须为 43，当前 %d", len(aesKey))
	}
	key, err := base64.StdEncoding.DecodeString(aesKey + "=")
	if err != nil {
		return nil, fmt.Errorf("EncodingAESKey 不是合法的 base64：%w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("EncodingAESKey 解码后必须为 32 字节，当前 %d", len(key))
	}
	return &Cryptor{appID: strings.TrimSpace(cfg.AppID), token: strings.TrimSpace(cfg.Token), key: key}, nil
}

// Token 返回配置的推送 Token。
func (c *Cryptor) Token() string { return c.token }

// AppID 返回配置的应用 AppID。
func (c *Cryptor) AppID() string { return c.appID }

// Decrypt 校验 msg_signature 后解密 Encrypt 密文，返回明文消息体。
// 明文布局：random(16B) + msg_len(4B 网络字节序) + msg + appid，appid 必须与配置一致。
func (c *Cryptor) Decrypt(msgSignature, timestamp, nonce, encryptB64 string) ([]byte, error) {
	if !VerifySignature(msgSignature, c.token, timestamp, nonce, encryptB64) {
		return nil, errors.New("msg_signature 校验失败")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(encryptB64)
	if err != nil {
		return nil, fmt.Errorf("密文 base64 解码失败：%w", err)
	}
	plain, err := aesCBCDecrypt(c.key, ciphertext)
	if err != nil {
		return nil, err
	}
	if len(plain) < 20 {
		return nil, errors.New("解密结果过短")
	}
	msgLen := int(binary.BigEndian.Uint32(plain[16:20]))
	if msgLen < 0 || 20+msgLen > len(plain) {
		return nil, errors.New("解密结果长度字段非法")
	}
	msg := plain[20 : 20+msgLen]
	if appID := string(plain[20+msgLen:]); appID != c.appID {
		return nil, fmt.Errorf("解密结果 appid 不匹配：%s", appID)
	}
	return append([]byte(nil), msg...), nil
}

// Encrypt 加密回包明文并生成回包签名字段（timestamp/nonce 由调用方给出）。
func (c *Cryptor) Encrypt(plain []byte, timestamp, nonce string) (encryptB64, msgSignature string, err error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", "", err
	}
	return c.encryptWithRandom(plain, timestamp, nonce, random)
}

func (c *Cryptor) encryptWithRandom(plain []byte, timestamp, nonce string, random []byte) (string, string, error) {
	full := make([]byte, 0, 16+4+len(plain)+len(c.appID))
	full = append(full, random...)
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(plain)))
	full = append(full, lenBuf[:]...)
	full = append(full, plain...)
	full = append(full, c.appID...)
	ciphertext, err := aesCBCEncrypt(c.key, full)
	if err != nil {
		return "", "", err
	}
	encryptB64 := base64.StdEncoding.EncodeToString(ciphertext)
	return encryptB64, Signature(c.token, timestamp, nonce, encryptB64), nil
}

// aesCBCEncrypt 用密钥前 16 字节作 IV 做 AES-CBC 加密，PKCS#7 填充（块大小 32，与微信约定一致）。
func aesCBCEncrypt(key, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padded := pkcs7Pad(plain, 32)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, key[:aes.BlockSize]).CryptBlocks(out, padded)
	return out, nil
}

// aesCBCDecrypt 解密并去除 PKCS#7 填充。
func aesCBCDecrypt(key, ciphertext []byte) ([]byte, error) {
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, errors.New("密文长度非法")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, key[:aes.BlockSize]).CryptBlocks(out, ciphertext)
	return pkcs7Unpad(out, 32)
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	return append(data, bytes.Repeat([]byte{byte(padding)}, padding)...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("填充数据为空")
	}
	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize || padding > len(data) {
		return nil, errors.New("PKCS#7 填充非法")
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, errors.New("PKCS#7 填充非法")
		}
	}
	return data[:len(data)-padding], nil
}
