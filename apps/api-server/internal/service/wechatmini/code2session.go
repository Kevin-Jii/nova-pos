package wechatmini

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Code2Session 用 wx.login 的 code 换取用户 openid（jscode2session，该接口不需要
// access_token）。只返回 openid：顾客点餐免登录，不落 session_key、不建登录态，
// openid 仅供 JSAPI 支付使用。
func (c *Client) Code2Session(ctx context.Context, code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", fmt.Errorf("微信登录 code 不能为空")
	}
	endpoint := apiBase + "/sns/jscode2session?appid=" + url.QueryEscape(c.config.AppID) + "&secret=" + url.QueryEscape(c.config.Secret) + "&js_code=" + url.QueryEscape(code) + "&grant_type=authorization_code"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用微信 code 换 openid 失败：%w", err)
	}
	defer resp.Body.Close()
	var out struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("解析微信 code 换 openid 响应失败：%w", err)
	}
	if out.ErrCode != 0 || out.OpenID == "" {
		return "", fmt.Errorf("微信 code 换 openid 失败（%d）：%s", out.ErrCode, out.ErrMsg)
	}
	return out.OpenID, nil
}
