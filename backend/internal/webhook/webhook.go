// Package webhook 把新邮件通知推送到飞书 / 钉钉 / 企业微信群机器人，或任意
// 自定义 HTTP 端点。自定义端点使用 HMAC-SHA256 签名请求体，便于接收方校验。
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// 支持的 Webhook 平台。
const (
	ProviderFeishu   = "feishu"
	ProviderDingTalk = "dingtalk"
	ProviderWeCom    = "wecom"
	ProviderCustom   = "custom"

	// EventMailReceived 新邮件成功投递到站内邮箱。
	EventMailReceived = "mail.received"
)

const defaultTimeout = 10 * time.Second

// Config Webhook 运行时配置。
type Config struct {
	Enabled  bool
	Provider string
	URL      string
	Secret   string
	Timeout  time.Duration
}

// Source 提供 Webhook 配置；*runtimecfg.Store 实现了该接口。
type Source interface {
	WebhookEnabled() bool
	WebhookProvider() string
	WebhookURL() string
	WebhookSecret() string
}

// ConfigFrom 从运行时配置构造 Webhook 配置。
func ConfigFrom(s Source) Config {
	if s == nil {
		return Config{}
	}
	return Config{
		Enabled:  s.WebhookEnabled(),
		Provider: NormalizeProvider(s.WebhookProvider()),
		URL:      strings.TrimSpace(s.WebhookURL()),
		Secret:   s.WebhookSecret(),
	}
}

// Event 新邮件事件。
type Event struct {
	Event   string    `json:"event"`
	Time    time.Time `json:"time"`
	To      string    `json:"to"`
	From    string    `json:"from"`
	Subject string    `json:"subject"`
	Folder  string    `json:"folder"`
	Preview string    `json:"preview,omitempty"`
}

// Text 返回适合群机器人阅读的纯文本通知。
func (e Event) Text() string {
	folder := e.Folder
	if folder == "" {
		folder = "inbox"
	}
	lines := []string{
		"📬 新邮件通知",
		"收件人: " + e.To,
		"发件人: " + e.From,
		"主题: " + e.Subject,
		"时间: " + e.Time.Local().Format("2006-01-02 15:04:05"),
	}
	if folder != "inbox" {
		lines = append(lines, "文件夹: "+folder)
	}
	if p := strings.TrimSpace(e.Preview); p != "" {
		lines = append(lines, "", p)
	}
	return strings.Join(lines, "\n")
}

// NormalizeProvider 把配置值归一化为受支持的平台；未知值按自定义处理。
func NormalizeProvider(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case ProviderFeishu, "lark", "飞书":
		return ProviderFeishu
	case ProviderDingTalk, "dingding", "钉钉":
		return ProviderDingTalk
	case ProviderWeCom, "wechat", "weixin", "企业微信":
		return ProviderWeCom
	default:
		return ProviderCustom
	}
}

// ValidProvider 判断是否为已支持的平台（空值视为有效，按 custom 处理）。
func ValidProvider(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", ProviderFeishu, "lark", ProviderDingTalk, "dingding", ProviderWeCom, "wechat", "weixin", ProviderCustom:
		return true
	}
	return false
}

// ValidateURL 校验 Webhook 地址：仅允许 http/https 且必须带主机名。
func ValidateURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("webhook 地址格式不正确")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("webhook 地址必须使用 http 或 https")
	}
	return nil
}

// Send 发送一条通知。ctx 用于取消请求；Config.Enabled 不在这里检查，
// 便于管理后台「测试」使用未启用的配置。
func Send(ctx context.Context, cfg Config, ev Event) error {
	if err := ValidateURL(cfg.URL); err != nil {
		return err
	}
	provider := NormalizeProvider(cfg.Provider)
	endpoint, body, headers, err := buildRequest(provider, cfg, ev)
	if err != nil {
		return err
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Sweetcorn-Webhook/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 Webhook 失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook 返回 HTTP %d: %s", resp.StatusCode, truncate(string(respBody), 300))
	}
	if provider != ProviderCustom {
		if err := checkPlatformResponse(provider, respBody); err != nil {
			return err
		}
	}
	return nil
}

// SendTest 发送一条测试通知。
func SendTest(ctx context.Context, cfg Config) error {
	cfg.Enabled = true
	return Send(ctx, cfg, Event{
		Event:   EventMailReceived,
		Time:    time.Now(),
		To:      "you@example.com",
		From:    "sender@example.com",
		Subject: "Sweetcorn Webhook 测试",
		Folder:  "inbox",
	})
}

func buildRequest(provider string, cfg Config, ev Event) (string, []byte, map[string]string, error) {
	text := ev.Text()
	switch provider {
	case ProviderFeishu:
		payload := map[string]any{
			"msg_type": "text",
			"content":  map[string]any{"text": text},
		}
		if cfg.Secret != "" {
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			payload["timestamp"] = ts
			payload["sign"] = feishuSign(ts, cfg.Secret)
		}
		b, err := json.Marshal(payload)
		return cfg.URL, b, nil, err

	case ProviderDingTalk:
		endpoint := cfg.URL
		if cfg.Secret != "" {
			ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
			u, err := url.Parse(endpoint)
			if err != nil {
				return "", nil, nil, err
			}
			q := u.Query()
			q.Set("timestamp", ts)
			q.Set("sign", dingTalkSign(ts, cfg.Secret))
			u.RawQuery = q.Encode()
			endpoint = u.String()
		}
		b, err := json.Marshal(map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": text},
		})
		return endpoint, b, nil, err

	case ProviderWeCom:
		b, err := json.Marshal(map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": text},
		})
		return cfg.URL, b, nil, err

	default:
		payload := struct {
			Event string `json:"event"`
			Text  string `json:"text"`
			Data  Event  `json:"data"`
		}{Event: ev.Event, Text: text, Data: ev}
		b, err := json.Marshal(payload)
		if err != nil {
			return "", nil, nil, err
		}
		headers := map[string]string{"X-Webhook-Event": ev.Event}
		if cfg.Secret != "" {
			headers["X-Webhook-Signature"] = "sha256=" + customSign(b, cfg.Secret)
		}
		return cfg.URL, b, headers, nil
	}
}

func checkPlatformResponse(provider string, body []byte) error {
	var r struct {
		Code       *int   `json:"code"`
		StatusCode *int   `json:"StatusCode"`
		ErrCode    *int   `json:"errcode"`
		Msg        string `json:"msg"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil // 非 JSON 响应但 HTTP 2xx，交给发送方自行判断
	}
	msg := r.Msg
	if msg == "" {
		msg = r.ErrMsg
	}
	if r.ErrCode != nil && *r.ErrCode != 0 {
		return fmt.Errorf("%s 返回错误 errcode=%d: %s", provider, *r.ErrCode, msg)
	}
	if r.Code != nil && *r.Code != 0 {
		return fmt.Errorf("%s 返回错误 code=%d: %s", provider, *r.Code, msg)
	}
	if r.StatusCode != nil && *r.StatusCode != 0 {
		return fmt.Errorf("%s 返回错误 StatusCode=%d: %s", provider, *r.StatusCode, msg)
	}
	return nil
}

// feishuSign 飞书自定义机器人签名：base64(HMAC-SHA256(key=timestamp+"\n"+secret, data=""))
func feishuSign(timestamp, secret string) string {
	mac := hmac.New(sha256.New, []byte(timestamp+"\n"+secret))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// dingTalkSign 钉钉加签：base64(HMAC-SHA256(key=secret, data=timestamp+"\n"+secret))
func dingTalkSign(timestamp, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "\n" + secret))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// customSign 自定义端点签名：hex(HMAC-SHA256(secret, body))
func customSign(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func truncate(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}
