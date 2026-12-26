package admintest

import (
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"
)

// Captcha reads the answer from the isolated test application's cache.
func Captcha(t testing.TB, client *laraveltest.Client) (string, string) {
	t.Helper()
	reply := client.GetJSON("/admin/auth/captcha").AssertOK().AssertCookiePresent("admin_captcha")
	id := reply.Cookie("admin_captcha").Value
	answer, ok, err := cache.Get[string](client.Context(), "admin:captcha:"+id)
	if err != nil || !ok {
		t.Fatalf("missing captcha in test cache: %v", err)
	}
	return id, answer
}

func LoginForm(t testing.TB, client *laraveltest.Client, account, password string) map[string]string {
	t.Helper()
	_, answer := Captcha(t, client)
	return map[string]string{
		"account": account, "password": password, "captcha": answer,
	}
}

// Login signs in through the admin API and returns the bearer token.
func Login(t testing.TB, client *laraveltest.Client, account, password string) string {
	t.Helper()
	reply := client.PostJSON("/admin/auth/login", LoginForm(t, client, account, password)).
		AssertOK().AssertJSONPath("code", 200).AssertJSONCount("data", 1).JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	token := reply.Data["token"]
	if token == "" {
		t.Fatal("login returned an empty token")
	}
	return token
}

// Create answers the interactive admin:create prompts.
func Create(client *laraveltest.Client, username, password string, flags ...string) *laraveltest.CommandResult {
	return client.CommandArgs(append([]string{"admin:create"}, flags...),
		laraveltest.Answer("管理员账号", username),
		laraveltest.Answer("管理员密码（明文显示）", password),
		laraveltest.Answer("确认使用该密码吗？", "yes"),
	)
}
