package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Never contact a real recipient in tests.
type lineTestTransport func(*http.Request) *http.Response

func (call lineTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return call(req), nil
}
func lineTestResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestLineConfirmAndRetry(t *testing.T) {
	id := "U" + strings.Repeat("1", 32)
	token := strings.Repeat("test", 9)
	text := "🎉 測試一則\nOVER ✅"
	var attempts int
	var original string
	var validated bool
	a := new(App)
	a.sender.client = &http.Client{Transport: lineTestTransport(func(r *http.Request) *http.Response {
		if r.URL.Host != "api.line.me" || r.URL.Scheme != "https" {
			t.Fatal("unexpected endpoint")
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			return lineTestResponse(401, "{}")
		}
		switch r.URL.Path {
		case "/v2/bot/info":
			return lineTestResponse(200, `{"displayName":"課程測試","basicId":"@sample"}`)
		case "/v2/bot/profile/" + id:
			return lineTestResponse(200, `{"displayName":"小禾"}`)
		case "/v2/bot/message/validate/push":
			validated = true
		case "/v2/bot/message/push":
			attempts++
			var payload struct {
				To       string
				Messages []struct{ Text string }
			}
			if json.NewDecoder(r.Body).Decode(&payload) != nil || payload.To != id || len(payload.Messages) != 1 || payload.Messages[0].Text != text {
				t.Fatal("wrong recipient or content")
			}
			key := r.Header.Get("X-Line-Retry-Key")
			if attempts == 1 {
				original = key
				return lineTestResponse(500, `{}`)
			}
			if key == "" || key != original {
				t.Fatal("retry lost its key")
			}
			res := lineTestResponse(409, `{}`)
			res.Header.Set("X-Line-Accepted-Request-Id", "accepted")
			return res
		default:
			t.Fatal("unexpected API call")
		}
		return lineTestResponse(200, "{}")
	})}
	acct, err := a.LineConnect(token, id)
	if err != nil || acct.Recipient != "小禾" || strings.Contains(acct.Mask, id) {
		t.Fatalf("connection failed: %v", err)
	}
	if _, err = a.LineConnect(token+"bad", id); err == nil || a.LineAccountStatus() != acct {
		t.Fatal("failed replacement discarded account")
	}
	key, err := a.LinePreview(LineCard{Kind: "text", Text: text})
	if err != nil || !validated || attempts != 0 {
		t.Fatal("preview must only validate")
	}
	if _, err = a.LineSend("wrong"); err == nil || attempts != 0 {
		t.Fatal("accepted wrong preview")
	}
	if _, err = a.LineSend(key); err == nil {
		t.Fatal("server error treated as success")
	}
	receipt, err := a.LineSend(key)
	if err != nil || receipt.RequestID != "accepted" {
		t.Fatal("retry not recognized")
	}
	if _, err = a.LineSend(key); err == nil || attempts != 2 {
		t.Fatal("replayed a sent preview")
	}
	key, err = a.LinePreview(LineCard{Kind: "text", Text: text})
	if err != nil {
		t.Fatal(err)
	}
	a.sender.draft.expires = time.Now().Add(-time.Minute)
	if _, err = a.LineSend(key); err == nil || attempts != 2 {
		t.Fatal("accepted expired preview")
	}
	if err = a.LineDisconnect(); err != nil || a.LineAccountStatus() != (LineAccount{}) || a.sender.token != "" || a.sender.user != "" || a.sender.draft.id != "" {
		t.Fatal("account not cleared")
	}
}

func TestLineInfoCard(t *testing.T) {
	c := LineCard{Kind: "info", Title: "課程通知", Body: "測試 ✅", Fields: []LineField{{"地點", "台北"}}, Actions: []LineAction{{"簡報", lineCourseHome}, {"下載", "https://github.com/lopinspeck/PocketElfStarter/releases/latest"}}}
	msg, err := c.message()
	if err != nil {
		t.Fatal(err)
	}
	raw := string(msg)
	for _, s := range []string{c.Title, c.Body, "台北場　12/29（二）", linePurple, lineMascot, lineSprout, c.Actions[1].URL} {
		if !strings.Contains(raw, s) {
			t.Errorf("missing %s", s)
		}
	}
	if strings.Index(raw, lineMascot) > strings.Index(raw, lineSprout) || strings.Contains(raw, "哈洛") || strings.Contains(raw, "丁俊廷") {
		t.Fatal("unexpected footer")
	}
	for _, bad := range []LineCard{
		{Kind: "text", Text: "  "}, {Kind: "text", Text: strings.Repeat("🎉", 2501)},
		{Kind: "info", Title: " "}, {Kind: "info", Title: "測試", Fields: []LineField{{"名稱", ""}}},
		{Kind: "info", Title: "測試", Actions: []LineAction{{"按鈕", "http://example.org"}}},
	} {
		if _, err := bad.message(); err == nil {
			t.Fatal("accepted invalid card")
		}
	}
}

func TestLineCheckWebhook(t *testing.T) {
	a := new(App)
	a.sender.token = "test"
	configured := false
	a.sender.client = &http.Client{Transport: lineTestTransport(func(r *http.Request) *http.Response {
		if strings.HasSuffix(r.URL.Path, "/endpoint") && r.Method == "GET" {
			if !configured {
				return lineTestResponse(404, "{}")
			}
			return lineTestResponse(200, `{"active":true,"endpoint":"https://example.org/line"}`)
		}
		if !configured || !strings.HasSuffix(r.URL.Path, "/webhook/test") || r.Method != "POST" {
			t.Fatal("unexpected change or send")
		}
		return lineTestResponse(200, `{"success":true,"statusCode":200}`)
	})}
	if msg, err := a.LineCheckWebhook(); err != nil || !strings.Contains(msg, "尚未設定") {
		t.Fatal("missing endpoint")
	}
	configured = true
	if msg, err := a.LineCheckWebhook(); err != nil || !strings.Contains(msg, "已啟用") {
		t.Fatal("failed webhook test")
	}
}
