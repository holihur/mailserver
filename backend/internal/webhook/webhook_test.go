package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func sampleEvent() Event {
	return Event{
		Event:   EventMailReceived,
		Time:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		To:      "me@example.com",
		From:    "sender@example.com",
		Subject: "Hello",
		Folder:  "inbox",
	}
}

func TestSendFeishuSigned(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		_, _ = io.WriteString(w, `{"code":0,"msg":"success"}`)
	}))
	defer srv.Close()

	cfg := Config{Provider: ProviderFeishu, URL: srv.URL, Secret: "s3cret"}
	if err := Send(context.Background(), cfg, sampleEvent()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got["msg_type"] != "text" {
		t.Fatalf("msg_type=%v", got["msg_type"])
	}
	ts, _ := got["timestamp"].(string)
	if ts == "" {
		t.Fatal("缺少 timestamp")
	}
	if got["sign"] != feishuSign(ts, "s3cret") {
		t.Fatalf("sign=%v want %v", got["sign"], feishuSign(ts, "s3cret"))
	}
	content := got["content"].(map[string]any)
	if content["text"] == "" {
		t.Fatal("缺少文本内容")
	}
}

func TestSendDingTalkSigned(t *testing.T) {
	var query string
	var payload map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_ = json.NewDecoder(r.Body).Decode(&payload)
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer srv.Close()

	cfg := Config{Provider: ProviderDingTalk, URL: srv.URL, Secret: "ding-secret"}
	if err := Send(context.Background(), cfg, sampleEvent()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}
	ts := values.Get("timestamp")
	if ts == "" {
		t.Fatal("缺少 timestamp")
	}
	if values.Get("sign") != dingTalkSign(ts, "ding-secret") {
		t.Fatalf("sign=%q", values.Get("sign"))
	}
	if payload["msgtype"] != "text" {
		t.Fatalf("msgtype=%v", payload["msgtype"])
	}
}

func TestSendWeCom(t *testing.T) {
	var payload map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&payload)
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer srv.Close()

	if err := Send(context.Background(), Config{Provider: ProviderWeCom, URL: srv.URL}, sampleEvent()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	text := payload["text"].(map[string]any)["content"].(string)
	if text == "" {
		t.Fatal("缺少文本内容")
	}
}

func TestSendCustomSignature(t *testing.T) {
	var body []byte
	var sig, event string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		sig = r.Header.Get("X-Webhook-Signature")
		event = r.Header.Get("X-Webhook-Event")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	cfg := Config{Provider: ProviderCustom, URL: srv.URL, Secret: "custom-secret"}
	if err := Send(context.Background(), cfg, sampleEvent()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	mac := hmac.New(sha256.New, []byte("custom-secret"))
	_, _ = mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if sig != want {
		t.Fatalf("signature=%q want %q", sig, want)
	}
	if event != EventMailReceived {
		t.Fatalf("event header=%q", event)
	}
	var payload struct {
		Event string `json:"event"`
		Text  string `json:"text"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Event != EventMailReceived || payload.Text == "" {
		t.Fatalf("payload=%+v", payload)
	}
}

func TestSendPlatformError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"errcode":310000,"errmsg":"invalid sign"}`)
	}))
	defer srv.Close()
	err := Send(context.Background(), Config{Provider: ProviderDingTalk, URL: srv.URL}, sampleEvent())
	if err == nil {
		t.Fatal("平台返回错误码时应失败")
	}
}

func TestSendHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "bad gateway")
	}))
	defer srv.Close()
	if err := Send(context.Background(), Config{Provider: ProviderCustom, URL: srv.URL}, sampleEvent()); err == nil {
		t.Fatal("非 2xx 应失败")
	}
}

func TestValidateURL(t *testing.T) {
	for _, u := range []string{"https://open.feishu.cn/open-apis/bot/v2/hook/x", "http://127.0.0.1:8080/hook"} {
		if err := ValidateURL(u); err != nil {
			t.Fatalf("ValidateURL(%q)=%v", u, err)
		}
	}
	for _, u := range []string{"", "not a url", "ftp://example.com/x", "https://"} {
		if err := ValidateURL(u); err == nil {
			t.Fatalf("ValidateURL(%q) 应失败", u)
		}
	}
}

func TestProviderHelpers(t *testing.T) {
	if NormalizeProvider("Lark") != ProviderFeishu || NormalizeProvider("钉钉") != ProviderDingTalk ||
		NormalizeProvider("weixin") != ProviderWeCom || NormalizeProvider("whatever") != ProviderCustom {
		t.Fatal("NormalizeProvider 异常")
	}
	if !ValidProvider("") || !ValidProvider("feishu") || !ValidProvider("custom") || ValidProvider("slack") {
		t.Fatal("ValidProvider 异常")
	}
}

func TestFeishuSignVector(t *testing.T) {
	// 固定输入，防止签名算法被意外改坏。
	mac := hmac.New(sha256.New, []byte("1700000000\nsecret"))
	want := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if got := feishuSign("1700000000", "secret"); got != want {
		t.Fatalf("feishuSign=%q want %q", got, want)
	}
}
