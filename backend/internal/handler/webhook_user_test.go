package handler

import (
	"strings"
	"testing"

	"mailserver/internal/model"
	"mailserver/internal/secret"
)

func TestApplyUserWebhookInput(t *testing.T) {
	secret.SetKey("unit-test-key")
	row := model.UserWebhook{}
	on := true

	// 启用但没有地址：拒绝
	if err := applyUserWebhookInput(&row, userWebhookInput{Enabled: &on, Provider: "feishu"}); err == nil {
		t.Fatal("启用但 URL 为空时应报错")
	}

	// 非法平台 / 非法 URL
	if err := applyUserWebhookInput(&row, userWebhookInput{Provider: "slack"}); err == nil {
		t.Fatal("未知平台应报错")
	}
	if err := applyUserWebhookInput(&row, userWebhookInput{Provider: "custom", URL: "ftp://x"}); err == nil {
		t.Fatal("非法协议应报错")
	}

	// 正常保存：密钥加密落库
	in := userWebhookInput{Enabled: &on, Provider: " Feishu ", URL: " https://open.feishu.cn/hook/x ", Secret: "s3cret"}
	if err := applyUserWebhookInput(&row, in); err != nil {
		t.Fatal(err)
	}
	if row.Provider != "feishu" || row.URL != "https://open.feishu.cn/hook/x" || !row.Enabled {
		t.Fatalf("row=%+v", row)
	}
	if row.SecretEnc == "" || strings.Contains(row.SecretEnc, "s3cret") {
		t.Fatal("密钥应加密保存")
	}
	view := viewUserWebhook(row)
	if !view.SecretSet || view.Provider != "feishu" {
		t.Fatalf("view=%+v", view)
	}

	// 空 secret：保留原密钥
	enc := row.SecretEnc
	if err := applyUserWebhookInput(&row, userWebhookInput{Enabled: &on, Provider: "custom", URL: "https://example.com/hook"}); err != nil {
		t.Fatal(err)
	}
	if row.SecretEnc != enc {
		t.Fatal("空 secret 应保留原密钥")
	}

	// 显式清除密钥
	if err := applyUserWebhookInput(&row, userWebhookInput{Enabled: &on, Provider: "custom", URL: "https://example.com/hook", ClearSecret: true}); err != nil {
		t.Fatal(err)
	}
	if row.SecretEnc != "" {
		t.Fatal("clear_secret 应清除密钥")
	}

	// 关闭时允许空 URL
	off := false
	if err := applyUserWebhookInput(&row, userWebhookInput{Enabled: &off, Provider: "custom"}); err != nil {
		t.Fatalf("关闭时允许空 URL: %v", err)
	}
}
