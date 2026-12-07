package wechatpush

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Format 是推送数据格式（与微信后台配置一致，接收端按包体自动识别）。
type Format int

const (
	FormatJSON Format = iota + 1
	FormatXML
)

// flexString 兼容 JSON 中字符串与数字两种写法的字段（如 MsgId）。
type flexString string

func (f *flexString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		*f = ""
		return nil
	}
	if trimmed[0] == '"' {
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return err
		}
		*f = flexString(value)
		return nil
	}
	*f = flexString(string(trimmed))
	return nil
}

func (f flexString) String() string { return string(f) }

// Message 是解密后的推送消息/事件（小程序与公众号共用字段模型）。
// Raw 保留原始明文包体，事件专有字段由业务处理器自行从 Raw 解析。
type Message struct {
	ToUserName   string     `json:"ToUserName" xml:"ToUserName"`
	FromUserName string     `json:"FromUserName" xml:"FromUserName"`
	CreateTime   int64      `json:"CreateTime" xml:"CreateTime"`
	MsgType      string     `json:"MsgType" xml:"MsgType"`
	Event        string     `json:"Event" xml:"Event"`
	MsgID        flexString `json:"MsgId" xml:"MsgId"`
	Content      string     `json:"Content" xml:"Content"`
	Raw          []byte     `json:"-" xml:"-"`
	Format       Format     `json:"-" xml:"-"`
}

// DedupeKey 返回去重键：有 MsgId 用 MsgId，否则用发送者+创建时间+类型+事件组合
// （微信对失败推送重试 3 次，窗口内重复到达应只处理一次）。
func (m *Message) DedupeKey(app string) string {
	if id := strings.TrimSpace(m.MsgID.String()); id != "" {
		return app + "|id|" + id
	}
	return app + "|evt|" + m.FromUserName + "|" + strconv.FormatInt(m.CreateTime, 10) + "|" + m.MsgType + "|" + m.Event
}

// envelope 是安全模式包体（JSON 与 XML 两种写法的 Encrypt 字段）。
type envelope struct {
	Encrypt string `json:"Encrypt" xml:"Encrypt"`
}

// DetectFormat 按包体首字节识别数据格式。
func DetectFormat(body []byte) Format {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '<' {
		return FormatXML
	}
	return FormatJSON
}

// ExtractEncrypt 取出安全模式包体的 Encrypt 字段；明文模式返回空串。
func ExtractEncrypt(body []byte, format Format) (string, error) {
	var env envelope
	var err error
	if format == FormatXML {
		err = xml.Unmarshal(body, &env)
	} else {
		err = json.Unmarshal(body, &env)
	}
	if err != nil {
		return "", fmt.Errorf("解析推送包体失败：%w", err)
	}
	return strings.TrimSpace(env.Encrypt), nil
}

// ParseMessage 解析明文包体为统一消息模型。
func ParseMessage(body []byte, format Format) (*Message, error) {
	msg := &Message{Raw: append([]byte(nil), body...), Format: format}
	var err error
	if format == FormatXML {
		err = xml.Unmarshal(body, msg)
	} else {
		err = json.Unmarshal(body, msg)
	}
	if err != nil {
		return nil, fmt.Errorf("解析推送消息失败：%w", err)
	}
	return msg, nil
}

// encryptedReply 是安全模式回包包体。
type encryptedReply struct {
	Encrypt      string `json:"Encrypt" xml:"Encrypt"`
	MsgSignature string `json:"MsgSignature" xml:"MsgSignature"`
	TimeStamp    int64  `json:"TimeStamp" xml:"TimeStamp"`
	Nonce        string `json:"Nonce" xml:"Nonce"`
}

type xmlReply struct {
	XMLName      xml.Name `xml:"xml"`
	Encrypt      string   `xml:"Encrypt"`
	MsgSignature string   `xml:"MsgSignature"`
	TimeStamp    int64    `xml:"TimeStamp"`
	Nonce        string   `xml:"Nonce"`
}

// MarshalEncryptedReply 把加密回包按数据格式序列化。
func MarshalEncryptedReply(encrypt, msgSignature string, timestamp int64, nonce string, format Format) ([]byte, error) {
	if format == FormatXML {
		return xml.Marshal(xmlReply{Encrypt: encrypt, MsgSignature: msgSignature, TimeStamp: timestamp, Nonce: nonce})
	}
	return json.Marshal(encryptedReply{Encrypt: encrypt, MsgSignature: msgSignature, TimeStamp: timestamp, Nonce: nonce})
}
