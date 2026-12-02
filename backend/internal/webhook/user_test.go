package webhook

import (
	"os"
	"testing"

	"mailserver/internal/db"
	"mailserver/internal/model"
	"mailserver/internal/secret"
)

func TestUserConfig(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL 未设置，跳过")
	}
	secret.SetKey("webhook-unit-key")
	g, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Exec("TRUNCATE user_webhooks RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}

	// 未配置
	if _, ok := UserConfig(g, 123); ok {
		t.Fatal("未配置时应返回 false")
	}

	enc, err := secret.Encrypt([]byte("sign-secret"))
	if err != nil {
		t.Fatal(err)
	}
	row := model.UserWebhook{
		UserID: 123, Enabled: true, Provider: "DingTalk",
		URL: "https://oapi.dingtalk.com/robot/send?access_token=x", SecretEnc: enc,
	}
	if err := g.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	cfg, ok := UserConfig(g, 123)
	if !ok || !cfg.Enabled || cfg.Provider != ProviderDingTalk || cfg.Secret != "sign-secret" {
		t.Fatalf("cfg=%+v ok=%v", cfg, ok)
	}
}
