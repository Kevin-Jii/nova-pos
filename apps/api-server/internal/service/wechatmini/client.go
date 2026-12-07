// Package wechatmini 是平台小程序的微信服务端接口客户端（平台级单例小程序，
// 全体租户共用）：负责 access_token 的获取与缓存、生成不限量小程序码。
// 凭据来自环境变量（见 bootstrap.LoadWechatMiniConfig），不落库、不写日志。
package wechatmini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	apiBase = "https://api.weixin.qq.com"
	// defaultCodeWidth 是小程序码边长（px），微信允许 280–1280。
	defaultCodeWidth = 430
	// tokenEarlyRefresh 在 access_token 到期前提前刷新的余量。
	tokenEarlyRefresh = 5 * time.Minute
)

// Config 是小程序客户端配置。
type Config struct {
	AppID      string
	Secret     string
	EnvVersion string // release / trial / develop
	LaunchPage string // 扫码打开的页面路径，如 pages/launch/index
}

// Client 是线程安全的小程序服务端接口客户端。
type Client struct {
	config     Config
	httpClient *http.Client

	mu          sync.Mutex
	accessToken string
	tokenExpiry time.Time
	codeCache   map[string]cachedCode
}

type cachedCode struct {
	image       []byte
	contentType string
}

// NewClient 构造客户端；AppID 与 Secret 必须齐全。
func NewClient(config Config) (*Client, error) {
	config.AppID = strings.TrimSpace(config.AppID)
	config.Secret = strings.TrimSpace(config.Secret)
	if config.AppID == "" || config.Secret == "" {
		return nil, fmt.Errorf("小程序 AppID 与 AppSecret 必须齐全")
	}
	if config.EnvVersion == "" {
		config.EnvVersion = "release"
	}
	if config.LaunchPage == "" {
		config.LaunchPage = "pages/launch/index"
	}
	return &Client{
		config:     config,
		httpClient: &http.Client{Timeout: 15 * time.Second},
		codeCache:  make(map[string]cachedCode),
	}, nil
}

// GetUnlimitedQRCode 生成 scene 对应的不限量小程序码图片（使用配置的默认版本）。
func (c *Client) GetUnlimitedQRCode(ctx context.Context, scene string) ([]byte, string, error) {
	return c.GetUnlimitedQRCodeVersion(ctx, scene, "")
}

// GetUnlimitedQRCodeVersion 按指定版本生成 scene 对应的不限量小程序码图片：
// envVersion 为空时用配置默认版本，取值 release（正式版）/ trial（体验版）/ develop（开发版）。
// 开发期联调可单独取体验版码，不必改服务端全局版本配置。同一 scene+版本进程内缓存，
// 桌码 token 不变则码图不变。返回图片字节与内容类型。
func (c *Client) GetUnlimitedQRCodeVersion(ctx context.Context, scene, envVersion string) ([]byte, string, error) {
	scene = strings.TrimSpace(scene)
	if scene == "" || len(scene) > 32 {
		return nil, "", fmt.Errorf("小程序码 scene 必须为 1–32 个字符")
	}
	envVersion = strings.TrimSpace(envVersion)
	if envVersion == "" {
		envVersion = c.config.EnvVersion
	}
	switch envVersion {
	case "release", "trial", "develop":
	default:
		return nil, "", fmt.Errorf("小程序码版本不合法：%s", envVersion)
	}
	cacheKey := scene + "|" + c.config.LaunchPage + "|" + envVersion
	c.mu.Lock()
	if cached, ok := c.codeCache[cacheKey]; ok {
		c.mu.Unlock()
		return cached.image, cached.contentType, nil
	}
	c.mu.Unlock()

	image, contentType, err := c.requestQRCode(ctx, scene, envVersion, false)
	if err != nil {
		return nil, "", err
	}
	c.mu.Lock()
	c.codeCache[cacheKey] = cachedCode{image: image, contentType: contentType}
	c.mu.Unlock()
	return image, contentType, nil
}

// requestQRCode 调 getwxacodeunlimit 生成小程序码；access_token 失效时刷新后重试一次。
func (c *Client) requestQRCode(ctx context.Context, scene, envVersion string, retried bool) ([]byte, string, error) {
	token, err := c.token(ctx)
	if err != nil {
		return nil, "", err
	}
	payload, err := json.Marshal(map[string]any{
		"scene":       scene,
		"page":        c.config.LaunchPage,
		"check_path":  false,
		"env_version": envVersion,
		"width":       defaultCodeWidth,
	})
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBase+"/wxa/getwxacodeunlimit?access_token="+url.QueryEscape(token), bytes.NewReader(payload))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("调用微信小程序码接口失败：%w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "", fmt.Errorf("读取微信小程序码响应失败：%w", err)
	}
	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "image/") {
		return body, contentType, nil
	}
	// 非图片响应即错误 JSON。
	var apiErr struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if json.Unmarshal(body, &apiErr) == nil && apiErr.ErrCode != 0 {
		if (apiErr.ErrCode == 40001 || apiErr.ErrCode == 42001) && !retried {
			c.invalidateToken()
			return c.requestQRCode(ctx, scene, envVersion, true)
		}
		return nil, "", fmt.Errorf("微信小程序码生成失败（%d）：%s", apiErr.ErrCode, apiErr.ErrMsg)
	}
	return nil, "", fmt.Errorf("微信小程序码接口返回异常响应（HTTP %d）", resp.StatusCode)
}

// token 返回缓存中的 access_token，过期（或临近过期）时重新获取。
func (c *Client) token(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.accessToken != "" && time.Now().Add(tokenEarlyRefresh).Before(c.tokenExpiry) {
		token := c.accessToken
		c.mu.Unlock()
		return token, nil
	}
	c.mu.Unlock()

	endpoint := apiBase + "/cgi-bin/token?grant_type=client_credential&appid=" + url.QueryEscape(c.config.AppID) + "&secret=" + url.QueryEscape(c.config.Secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取小程序 access_token 失败：%w", err)
	}
	defer resp.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("解析小程序 access_token 响应失败：%w", err)
	}
	if out.ErrCode != 0 || out.AccessToken == "" {
		return "", fmt.Errorf("获取小程序 access_token 失败（%d）：%s", out.ErrCode, out.ErrMsg)
	}
	c.mu.Lock()
	c.accessToken = out.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	c.mu.Unlock()
	return out.AccessToken, nil
}

// invalidateToken 清除缓存的 access_token（微信侧判定失效时强制下次重新获取）。
func (c *Client) invalidateToken() {
	c.mu.Lock()
	c.accessToken = ""
	c.tokenExpiry = time.Time{}
	c.mu.Unlock()
}
