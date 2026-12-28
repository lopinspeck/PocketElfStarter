package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

type LineAccount struct {
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	Recipient string `json:"recipient"`
	Mask      string `json:"mask"`
}
type lineDraft struct {
	id      string
	message json.RawMessage
	expires time.Time
}
type lineSender struct {
	mu          sync.Mutex
	client      *http.Client
	token, user string
	account     LineAccount
	draft       lineDraft
}
type LineReceipt struct {
	Status    int    `json:"status"`
	RequestID string `json:"requestId"`
}

var lineUserPattern = regexp.MustCompile(`^U[0-9A-Fa-f]{32}$`)
var errLineBusy = errors.New("正在處理上一個要求，請稍候。")
var errLineAccount = errors.New("請先輸入 Channel access token 和 Your user ID，並檢查連線。")
var lineHTTP = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}

func (s *lineSender) call(path string, body any, retry string, dest any) (LineReceipt, error) {
	var receipt LineReceipt
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		method = http.MethodPost
		data, err := json.Marshal(body)
		if err != nil {
			return receipt, errors.New("無法建立訊息。")
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, "https://api.line.me/v2/bot/"+path, reader)
	if err != nil {
		return receipt, errors.New("無法建立 LINE 連線。")
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if retry != "" {
		req.Header.Set("X-Line-Retry-Key", retry)
	}
	cli := s.client
	if cli == nil {
		cli = lineHTTP
	}
	res, err := cli.Do(req)
	if err != nil {
		if retry != "" {
			return receipt, errors.New("還沒收到 LINE 的結果。請先看手機，必要時在這個畫面按原按鈕重試，避免重複發送。")
		}
		return receipt, errors.New("無法連上 LINE，請檢查網路後再試。")
	}
	defer res.Body.Close()
	receipt.Status = res.StatusCode
	receipt.RequestID = res.Header.Get("X-Line-Request-Id")
	if receipt.Status == 409 && retry != "" && res.Header.Get("X-Line-Accepted-Request-Id") != "" {
		receipt.RequestID = res.Header.Get("X-Line-Accepted-Request-Id")
		return receipt, nil
	}
	if receipt.Status != 200 {
		switch receipt.Status {
		case 400:
			if path == "message/push" {
				return receipt, errors.New("LINE 未接受發送。請核對收件人的 Your user ID 與官方帳號是否相符。")
			}
			if path == "message/reply" {
				return receipt, errors.New("回覆失敗。請確認 replyToken 仍有效且未用過。")
			}
			return receipt, errors.New("LINE 未接受這份資料，請檢查欄位、字數或網址。")
		case 401, 403:
			return receipt, errors.New("LINE 未授權。請核對 Messaging API 分頁中的 Channel access token。")
		case 404:
			return receipt, errors.New("查不到這項 LINE 設定。")
		case 429:
			return receipt, errors.New("LINE 已達發送額度或要求太頻繁，請檢查用量後再試。")
		default:
			return receipt, fmt.Errorf("LINE 回傳 HTTP %d，請稍後重試。", receipt.Status)
		}
	}
	if dest != nil {
		if err := json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(dest); err != nil {
			return receipt, errors.New("無法讀取 LINE 回傳資料。")
		}
	}
	return receipt, nil
}

func (a *App) LineConnect(token, user string) (LineAccount, error) {
	s := &a.sender
	if !s.mu.TryLock() {
		return LineAccount{}, errLineBusy
	}
	defer s.mu.Unlock()
	token = strings.TrimSpace(token)
	user = strings.TrimSpace(user)
	if token == "" {
		token = s.token
	}
	if user == "" {
		user = s.user
	}
	if len(token) < 16 || len(token) > 4096 || strings.ContainsAny(token, " \r\n\t") {
		return LineAccount{}, errors.New("請貼上完整的 Channel access token。")
	}
	if !lineUserPattern.MatchString(user) {
		return LineAccount{}, errors.New("Your user ID 應為 U 開頭，後面有 32 個英數字。")
	}
	var bot struct{ DisplayName, BasicID string }
	// Validate the replacement before removing a working session.
	trial := lineSender{client: s.client, token: token}
	if _, err := trial.call("info", nil, "", &bot); err != nil {
		return LineAccount{}, err
	}
	if bot.DisplayName == "" {
		return LineAccount{}, errors.New("無法讀取官方帳號名稱。")
	}
	var profile struct{ DisplayName string }
	_, _ = trial.call("profile/"+user, nil, "", &profile)
	s.clear()
	s.token, s.user = token, user
	s.account = LineAccount{Name: bot.DisplayName, Handle: bot.BasicID, Recipient: profile.DisplayName, Mask: user[:5] + "…" + user[len(user)-4:]}
	return s.account, nil
}
func (s *lineSender) clear() {
	s.token = ""
	s.user = ""
	s.draft = lineDraft{}
	s.account = LineAccount{}
}
func (a *App) LineDisconnect() error {
	s := &a.sender
	if !s.mu.TryLock() {
		return errLineBusy
	}
	defer s.mu.Unlock()
	s.clear()
	return nil
}
func (a *App) LineAccountStatus() LineAccount {
	a.sender.mu.Lock()
	defer a.sender.mu.Unlock()
	return a.sender.account
}
func retryID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Validate the exact card first. Confirmation can only send the stored draft to this account.
func (a *App) LinePreview(c LineCard) (string, error) {
	s := &a.sender
	if !s.mu.TryLock() {
		return "", errLineBusy
	}
	defer s.mu.Unlock()
	if s.token == "" {
		return "", errLineAccount
	}
	msg, err := c.message()
	if err != nil {
		return "", err
	}
	if bytes.Equal(s.draft.message, msg) && time.Now().Before(s.draft.expires) {
		return s.draft.id, nil
	}
	s.draft = lineDraft{}
	if _, err = s.call("message/validate/push", lineObject{"messages": []json.RawMessage{msg}}, "", nil); err != nil {
		return "", err
	}
	s.draft = lineDraft{id: retryID(), message: msg, expires: time.Now().Add(10 * time.Minute)}
	return s.draft.id, nil
}
func (a *App) LineSend(ticket string) (LineReceipt, error) {
	s := &a.sender
	if !s.mu.TryLock() {
		return LineReceipt{}, errLineBusy
	}
	defer s.mu.Unlock()
	if s.token == "" {
		return LineReceipt{}, errLineAccount
	}
	if ticket == "" || s.draft.id != ticket || time.Now().After(s.draft.expires) {
		return LineReceipt{}, errors.New("預覽已失效。請重新確認內容。")
	}
	r, err := s.call("message/push", lineObject{"to": s.user, "messages": []json.RawMessage{s.draft.message}}, s.draft.id, nil)
	if err == nil {
		s.draft = lineDraft{}
	}
	return r, err
}

// Ask LINE to test the configured endpoint without changing it or sending a chat message.
func (a *App) LineCheckWebhook() (string, error) {
	s := &a.sender
	if !s.mu.TryLock() {
		return "", errLineBusy
	}
	defer s.mu.Unlock()
	if s.token == "" {
		return "", errLineAccount
	}
	var cfg struct {
		Endpoint string
		Active   bool
	}
	r, err := s.call("channel/webhook/endpoint", nil, "", &cfg)
	if r.Status == 404 || (err == nil && cfg.Endpoint == "") {
		return "尚未設定 Webhook。可以傳訊給自己。要接收手機訊息，請先在 Messaging API 設定 Webhook URL。", nil
	}
	if err != nil {
		return "", err
	}
	var test struct {
		Success    bool
		StatusCode int
	}
	if _, err = s.call("channel/webhook/test", lineObject{}, "", &test); err != nil {
		return "", err
	}
	if !test.Success {
		if test.StatusCode > 0 {
			return "", fmt.Errorf("Webhook 測試失敗，收件程式回傳 HTTP %d。", test.StatusCode)
		}
		return "", errors.New("Webhook 沒有成功回應。請檢查收件程式與網址。")
	}
	if !cfg.Active {
		return "Webhook 網址可連線。請在 Messaging API 開啟 Use webhook，才會收到手機傳來的訊息。", nil
	}
	return "Webhook 已啟用，收件程式有回應。請從手機傳訊息給官方帳號，確認實際回覆。", nil
}
