package wechatpush

import (
	"context"
	"strings"
	"testing"
)

// 官方文档示例参数：Token=AAAAA，EncodingAESKey=43 个 A，AppID=wxba5fad812f8e6fb9。
func docCryptor(t *testing.T) *Cryptor {
	t.Helper()
	cryptor, err := NewCryptor(AppConfig{AppID: "wxba5fad812f8e6fb9", Token: "AAAAA", EncodingAESKey: strings.Repeat("A", 43)})
	if err != nil {
		t.Fatal(err)
	}
	return cryptor
}

// TestURLSignatureUsesOfficialVector 用文档的 URL 验证示例校验签名算法。
func TestURLSignatureUsesOfficialVector(t *testing.T) {
	if got := Signature("AAAAA", "1714036504", "1514711492"); got != "f464b24fc39322e44b38aa78f5edd27bd1441696" {
		t.Fatalf("签名不匹配：%s", got)
	}
}

// TestDecryptOfficialReplyVector 用文档回包示例的密文反向验证解密与 appid 校验。
func TestDecryptOfficialReplyVector(t *testing.T) {
	cryptor := docCryptor(t)
	const encrypt = "ELGduP2YcVatjqIS+eZbp80MNLoAUWvzzyJxgGzxZO/5sAvd070Bs6qrLARC9nVHm48Y4hyRbtzve1L32tmxSQ=="
	plain, err := cryptor.Decrypt("1b9339964ed2e271e7c7b6ff2b0ef902fc94dea1", "1713424427", "415670741", encrypt)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != `{"demo_resp":"good luck"}` {
		t.Fatalf("明文不匹配：%s", plain)
	}
}

// TestEncryptOfficialReplyVector 用文档回包示例校验加密布局（固定随机串后应与官方密文一致）。
func TestEncryptOfficialReplyVector(t *testing.T) {
	cryptor := docCryptor(t)
	encrypt, signature, err := cryptor.encryptWithRandom([]byte(`{"demo_resp":"good luck"}`), "1713424427", "415670741", []byte("707722b803182950"))
	if err != nil {
		t.Fatal(err)
	}
	if encrypt != "ELGduP2YcVatjqIS+eZbp80MNLoAUWvzzyJxgGzxZO/5sAvd070Bs6qrLARC9nVHm48Y4hyRbtzve1L32tmxSQ==" {
		t.Fatalf("密文不匹配：%s", encrypt)
	}
	if signature != "1b9339964ed2e271e7c7b6ff2b0ef902fc94dea1" {
		t.Fatalf("回包签名不匹配：%s", signature)
	}
}

// TestParseMessageAndDedupe 验证 JSON/XML 两种格式解析与去重。
func TestParseMessageAndDedupe(t *testing.T) {
	jsonBody := []byte(`{"ToUserName":"gh_x","FromUserName":"oUser","CreateTime":1714037059,"MsgType":"event","Event":"subscribe","MsgId":12345}`)
	msg, err := ParseMessage(jsonBody, FormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Event != "subscribe" || msg.MsgID.String() != "12345" {
		t.Fatalf("JSON 解析不正确：%+v", msg)
	}
	xmlBody := []byte(`<xml><ToUserName><![CDATA[gh_x]]></ToUserName><FromUserName><![CDATA[oUser]]></FromUserName><CreateTime>1714037059</CreateTime><MsgType><![CDATA[event]]></MsgType><Event><![CDATA[subscribe]]></Event></xml>`)
	msg, err = ParseMessage(xmlBody, FormatXML)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Event != "subscribe" || msg.CreateTime != 1714037059 {
		t.Fatalf("XML 解析不正确：%+v", msg)
	}
	dispatcher := NewDispatcher()
	if _, err := dispatcher.Dispatch(context.Background(), "miniprogram", msg); err != nil {
		t.Fatal(err)
	}
	calls := 0
	dispatcher.On("event", "subscribe", func(ctx context.Context, m *Message) (*Reply, error) { calls++; return nil, nil })
	// 同一条消息（同 FromUserName+CreateTime）再次到达应被去重，不触发处理器。
	if _, err := dispatcher.Dispatch(context.Background(), "miniprogram", msg); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("重复推送不应触发处理器，实际触发 %d 次", calls)
	}
}
