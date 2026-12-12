package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestQzhuaUserNameFallback 锁定用户名回退链：username → preferred_username →
// nickname → name → email → 默认「轻爪用户」。这是登录后侧栏显示名的来源，
// 顺序错了会让用户看到邮箱或空名字。
func TestQzhuaUserNameFallback(t *testing.T) {
	cases := []struct {
		name string
		user qzhuaUser
		want string
	}{
		{"username 优先", qzhuaUser{Username: "alice", PreferredUsername: "alice_p", Email: "a@x.com"}, "alice"},
		{"回退 preferred_username", qzhuaUser{PreferredUsername: "alice_p", Nickname: "nick", Email: "a@x.com"}, "alice_p"},
		{"回退 nickname", qzhuaUser{Nickname: "nick", Name: "Al", Email: "a@x.com"}, "nick"},
		{"回退 name", qzhuaUser{Name: "Al", Email: "a@x.com"}, "Al"},
		{"回退 email", qzhuaUser{Email: "a@x.com"}, "a@x.com"},
		{"全空用默认", qzhuaUser{}, "轻爪用户"},
		{"空白字符串视为空", qzhuaUser{Username: "   ", Email: "a@x.com"}, "a@x.com"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := qzhuaUserName(c.user); got != c.want {
				t.Fatalf("qzhuaUserName = %q, want %q", got, c.want)
			}
		})
	}
}

// TestQzhuaUserPictureFallback 头像回退：picture 优先，否则 avatar，都没有则为空。
func TestQzhuaUserPictureFallback(t *testing.T) {
	if got := qzhuaUserPicture(qzhuaUser{Picture: "p.png", Avatar: "a.png"}); got != "p.png" {
		t.Fatalf("应优先 picture，got %q", got)
	}
	if got := qzhuaUserPicture(qzhuaUser{Avatar: "a.png"}); got != "a.png" {
		t.Fatalf("应回退 avatar，got %q", got)
	}
	if got := qzhuaUserPicture(qzhuaUser{}); got != "" {
		t.Fatalf("都为空应返回空串，got %q", got)
	}
}

// deviceTokenServer 起一个模拟 OIDC 令牌端点的服务，按给定状态码与响应体返回。
func deviceTokenServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("令牌端点应为 POST，got %s", r.Method)
		}
		// 顺带校验设备码轮询必须带正确的表单字段
		if err := r.ParseForm(); err != nil {
			t.Errorf("解析表单失败: %v", err)
		}
		if r.Form.Get("grant_type") != qzhuaDeviceGrant {
			t.Errorf("grant_type = %q, want %q", r.Form.Get("grant_type"), qzhuaDeviceGrant)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestPollDeviceTokenSuccess 正常拿到 access_token 时返回 ok 状态。
func TestPollDeviceTokenSuccess(t *testing.T) {
	srv := deviceTokenServer(t, http.StatusOK, `{"access_token":"tok_123","refresh_token":"ref_1","expires_in":3600}`)
	cfg := qzhuaOIDCConfig{TokenEndpoint: srv.URL}
	tok, state, err := pollQZhuaDeviceTokenOnce(context.Background(), srv.Client(), cfg, "cid", "dev")
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if state != "ok" || tok.AccessToken != "tok_123" {
		t.Fatalf("state=%q token=%q，want ok/tok_123", state, tok.AccessToken)
	}
}

// TestPollDeviceTokenPendingThenSlowDown RFC 8628 的 authorization_pending 与
// slow_down 都必须被识别成可继续轮询的非错误状态。
func TestPollDeviceTokenPendingThenSlowDown(t *testing.T) {
	cases := []struct {
		errField string
		want     string
	}{
		{"authorization_pending", "pending"},
		{"slow_down", "slow_down"},
	}
	for _, c := range cases {
		t.Run(c.errField, func(t *testing.T) {
			body := `{"error":"` + c.errField + `"}`
			srv := deviceTokenServer(t, http.StatusBadRequest, body)
			cfg := qzhuaOIDCConfig{TokenEndpoint: srv.URL}
			_, state, err := pollQZhuaDeviceTokenOnce(context.Background(), srv.Client(), cfg, "cid", "dev")
			if err != nil {
				t.Fatalf("%s 不应视为错误: %v", c.errField, err)
			}
			if state != c.want {
				t.Fatalf("state=%q, want %q", state, c.want)
			}
		})
	}
}

// TestPollDeviceTokenFatalErrors access_denied / expired_token 属于终止性错误，
// 必须返回 error 让上层停止轮询。
func TestPollDeviceTokenFatalErrors(t *testing.T) {
	cases := []string{"access_denied", "expired_token"}
	for _, ef := range cases {
		t.Run(ef, func(t *testing.T) {
			srv := deviceTokenServer(t, http.StatusBadRequest, `{"error":"`+ef+`"}`)
			cfg := qzhuaOIDCConfig{TokenEndpoint: srv.URL}
			_, state, err := pollQZhuaDeviceTokenOnce(context.Background(), srv.Client(), cfg, "cid", "dev")
			if err == nil {
				t.Fatalf("%s 应返回错误", ef)
			}
			if state != "" {
				t.Fatalf("终止性错误不应带可继续状态，got %q", state)
			}
			if !strings.Contains(err.Error(), "重新开始登录") {
				t.Fatalf("错误文案应提示重新登录，got %q", err.Error())
			}
		})
	}
}

// TestPollDeviceTokenEmptyAccessToken 2xx 但缺 access_token 要当作错误，
// 防止把空令牌写进登录态。
func TestPollDeviceTokenEmptyAccessToken(t *testing.T) {
	srv := deviceTokenServer(t, http.StatusOK, `{"refresh_token":"ref"}`)
	cfg := qzhuaOIDCConfig{TokenEndpoint: srv.URL}
	_, _, err := pollQZhuaDeviceTokenOnce(context.Background(), srv.Client(), cfg, "cid", "dev")
	if err == nil {
		t.Fatal("缺 access_token 应报错")
	}
}

// TestPollDeviceTokenContextCancelled 上下文取消必须原样返回 ctx.Err()，
// 不能被当成网络抖动而继续轮询（这是之前修过的「取消卡住」类问题）。
func TestPollDeviceTokenContextCancelled(t *testing.T) {
	srv := deviceTokenServer(t, http.StatusOK, `{}`)
	cfg := qzhuaOIDCConfig{TokenEndpoint: srv.URL}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 请求前即取消
	_, _, err := pollQZhuaDeviceTokenOnce(ctx, srv.Client(), cfg, "cid", "dev")
	if err == nil {
		t.Fatal("已取消的上下文应返回错误")
	}
}
