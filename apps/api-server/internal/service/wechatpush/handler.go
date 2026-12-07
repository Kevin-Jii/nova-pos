package wechatpush

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
)

// Reply 是业务处理器给微信的回包明文（与请求同数据格式）；返回 nil 表示回复 success。
type Reply struct {
	Body []byte
}

// HandleFunc 是业务消息处理器：在 5 秒内返回，耗时工作应自行转异步。
type HandleFunc func(ctx context.Context, msg *Message) (*Reply, error)

// Dispatcher 按 (MsgType, Event) 路由推送消息，并对微信的重试推送去重。
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string]HandleFunc
	dedupe   *deduper
}

// NewDispatcher 构造分发器。未注册处理器的消息只记录日志并回复 success。
func NewDispatcher() *Dispatcher {
	return &Dispatcher{handlers: make(map[string]HandleFunc), dedupe: newDeduper(15 * time.Minute)}
}

// On 注册处理器：event 为空匹配该 MsgType 的全部消息；msgType 为 "*" 匹配全部类型。
func (d *Dispatcher) On(msgType, event string, fn HandleFunc) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[msgType+"|"+event] = fn
}

func (d *Dispatcher) lookup(msgType, event string) HandleFunc {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, key := range []string{msgType + "|" + event, msgType + "|", "*|" + event, "*|"} {
		if fn, ok := d.handlers[key]; ok {
			return fn
		}
	}
	return nil
}

// Dispatch 去重后分发一条消息；重复推送直接返回 nil（回复 success，不重复处理）。
func (d *Dispatcher) Dispatch(ctx context.Context, app string, msg *Message) (*Reply, error) {
	if !d.dedupe.first(msg.DedupeKey(app)) {
		glog.Infof(ctx, "wechatpush: 重复推送已忽略 app=%s type=%s event=%s from=%s", app, msg.MsgType, msg.Event, msg.FromUserName)
		return nil, nil
	}
	fn := d.lookup(msg.MsgType, msg.Event)
	if fn == nil {
		glog.Infof(ctx, "wechatpush: 收到推送（无注册处理器）app=%s type=%s event=%s from=%s", app, msg.MsgType, msg.Event, msg.FromUserName)
		return nil, nil
	}
	return fn(ctx, msg)
}

// deduper 是进程内去重表（微信推送失败会重试 3 次）。
type deduper struct {
	mu   sync.Mutex
	ttl  time.Duration
	seen map[string]time.Time
}

func newDeduper(ttl time.Duration) *deduper {
	return &deduper{ttl: ttl, seen: make(map[string]time.Time)}
}

// first 首次见到 key 返回 true 并记录；窗口内重复返回 false。
func (d *deduper) first(key string) bool {
	now := time.Now()
	d.mu.Lock()
	defer d.mu.Unlock()
	if at, ok := d.seen[key]; ok && now.Sub(at) < d.ttl {
		return false
	}
	d.seen[key] = now
	if len(d.seen) > 8192 {
		for k, at := range d.seen {
			if now.Sub(at) >= d.ttl {
				delete(d.seen, k)
			}
		}
	}
	return true
}

// Handler 返回绑定到服务端的原始请求处理器（GET 做 URL 验证，POST 接收推送）。
// 任何失败都回 HTTP 200 空串或 success，避免触发微信无意义的重试与告警。
func Handler(app string, cryptor *Cryptor, dispatcher *Dispatcher) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		ctx := r.Context()
		if r.Method == "GET" {
			signature := r.GetQuery("signature").String()
			timestamp := r.GetQuery("timestamp").String()
			nonce := r.GetQuery("nonce").String()
			echostr := r.GetQuery("echostr").String()
			if VerifySignature(signature, cryptor.Token(), timestamp, nonce) {
				r.Response.WriteString(echostr)
				return
			}
			glog.Warningf(ctx, "wechatpush: URL 验证签名不匹配 app=%s", app)
			r.Response.WriteString("")
			return
		}
		body := r.GetBody()
		format := DetectFormat(body)
		timestamp := r.GetQuery("timestamp").String()
		nonce := r.GetQuery("nonce").String()
		encrypt, err := ExtractEncrypt(body, format)
		if err != nil {
			glog.Warningf(ctx, "wechatpush: 包体解析失败 app=%s err=%v", app, err)
			r.Response.WriteString("")
			return
		}
		plain := body
		encrypted := encrypt != ""
		if encrypted {
			plain, err = cryptor.Decrypt(r.GetQuery("msg_signature").String(), timestamp, nonce, encrypt)
			if err != nil {
				glog.Warningf(ctx, "wechatpush: 解密失败 app=%s err=%v", app, err)
				r.Response.WriteString("")
				return
			}
		} else if !VerifySignature(r.GetQuery("signature").String(), cryptor.Token(), timestamp, nonce) {
			glog.Warningf(ctx, "wechatpush: 明文推送签名不匹配 app=%s", app)
			r.Response.WriteString("")
			return
		}
		msg, err := ParseMessage(plain, format)
		if err != nil {
			glog.Warningf(ctx, "wechatpush: 消息解析失败 app=%s err=%v", app, err)
			r.Response.WriteString("")
			return
		}
		reply, err := dispatcher.Dispatch(ctx, app, msg)
		if err != nil {
			glog.Warningf(ctx, "wechatpush: 处理失败 app=%s type=%s event=%s err=%v", app, msg.MsgType, msg.Event, err)
			reply = nil
		}
		if reply == nil || len(reply.Body) == 0 {
			r.Response.WriteString("success")
			return
		}
		if !encrypted {
			r.Response.Write(reply.Body)
			return
		}
		replyTimestamp := strconv.FormatInt(time.Now().Unix(), 10)
		encryptB64, msgSignature, err := cryptor.Encrypt(reply.Body, replyTimestamp, nonce)
		if err != nil {
			glog.Warningf(ctx, "wechatpush: 回包加密失败 app=%s err=%v", app, err)
			r.Response.WriteString("")
			return
		}
		ts, _ := strconv.ParseInt(replyTimestamp, 10, 64)
		payload, err := MarshalEncryptedReply(encryptB64, msgSignature, ts, nonce, format)
		if err != nil {
			r.Response.WriteString("")
			return
		}
		r.Response.Write(payload)
	}
}
