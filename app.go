package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

var stepLimits = map[string]int{"bank": 6, "veil": 10, "todo": 6, "line": 4}
var errModule = errors.New("請選擇百寶袋中的一個實作工具。")

func valid(id string) bool { return stepLimits[id] > 0 }

type App struct {
	sender  lineSender
	ctx     context.Context
	dir     string
	db      *sql.DB
	initErr error
	mu      sync.Mutex
}
type Blueprint struct {
	Version int      `json:"version"`
	ID      string   `json:"id"`
	Prompt  string   `json:"prompt"`
	Fields  []string `json:"fields"`
}
type State struct {
	Modules   map[string]Blueprint `json:"modules"`
	Issues    map[string]string    `json:"issues"`
	Steps     []string             `json:"steps"`
	Bookmarks map[string]int       `json:"bookmarks"`
}
type Record struct {
	Key    int64             `json:"key"`
	Values map[string]string `json:"values"`
}

func openDB(root string) (*sql.DB, error) {
	dir := filepath.Join(root, ".local")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "learning.sqlite"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=3000;
    CREATE TABLE IF NOT EXISTS progress (module TEXT NOT NULL, step INTEGER NOT NULL, PRIMARY KEY(module,step));
    CREATE TABLE IF NOT EXISTS lesson_bookmarks (module TEXT PRIMARY KEY, step INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS prototype_rows (
        row_id INTEGER PRIMARY KEY AUTOINCREMENT, module TEXT NOT NULL, content TEXT NOT NULL);
    CREATE INDEX IF NOT EXISTS ix_rows_module ON prototype_rows(module,row_id);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	// In the four-step course step 4 was export. It must never be counted
	// as completion of the new currency exercise on upgrade or restart.
	tx, err := db.Begin()
	if err == nil {
		_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS course_migrations (id TEXT PRIMARY KEY);
          INSERT OR IGNORE INTO progress(module,step)
          SELECT 'bank',6 FROM progress WHERE module='bank' AND step=4
            AND NOT EXISTS(SELECT 1 FROM course_migrations WHERE id='bank-six');
          DELETE FROM progress WHERE module='bank' AND step=4
            AND NOT EXISTS(SELECT 1 FROM course_migrations WHERE id='bank-six');
          INSERT OR IGNORE INTO course_migrations(id) VALUES ('bank-six');`)
		if err == nil {
			err = tx.Commit()
		} else {
			_ = tx.Rollback()
		}
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (a *App) ready() error {
	if a.initErr != nil || a.db == nil {
		return errors.New("無法寫入練習資料。請完整解壓到可寫入的資料夾後再開啟。")
	}
	return nil
}

func checkSpec(b Blueprint) error {
	if !valid(b.ID) {
		return errModule
	}
	if b.Version != 1 || strings.TrimSpace(b.Prompt) == "" || utf8.RuneCountInString(b.Prompt) > 4000 {
		return errors.New("請提供 1 到 4,000 字的需求說明，使用第 1 版模組格式。")
	}
	if len(b.Fields) == 0 || len(b.Fields) > 12 {
		return errors.New("請設定 1 至 12 個欄位。")
	}
	seen := map[string]bool{}
	for _, f := range b.Fields {
		if f == "" || strings.TrimSpace(f) != f || utf8.RuneCountInString(f) > 24 || seen[f] || strings.IndexFunc(f, unicode.IsControl) >= 0 || f == "__proto__" || f == "constructor" || f == "prototype" {
			return errors.New("欄名請用 1 至 24 個字，避免重複、控制字元或保留字。")
		}
		seen[f] = true
	}
	return nil
}

func (a *App) specPath(id string) string { return filepath.Join(a.dir, "modules", id, "module.json") }
func (a *App) readSpec(id string) (Blueprint, error) {
	var b Blueprint
	if !valid(id) {
		return b, errModule
	}
	path := a.specPath(id)
	info, err := os.Lstat(path)
	if err != nil {
		return b, err
	}
	if !info.Mode().IsRegular() || info.Size() > 65536 {
		return b, errors.New("設定檔必須是一般 JSON 檔，大小不超過 64 KB。")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return b, err
	}
	if json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &b) != nil || b.ID != id {
		return b, errors.New("請檢查 module.json 的格式和模組代號。")
	}
	return b, checkSpec(b)
}

func (a *App) Workspace() (State, error) {
	s := State{Modules: map[string]Blueprint{}, Issues: map[string]string{}, Steps: []string{}}
	if err := a.ready(); err != nil {
		return s, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for id := range stepLimits {
		b, err := a.readSpec(id)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			s.Issues[id] = err.Error()
			continue
		}
		s.Modules[id] = b
	}
	s.Bookmarks = make(map[string]int)
	marks, err := a.db.Query("SELECT module,step FROM lesson_bookmarks")
	if err != nil {
		return s, err
	}
	for marks.Next() {
		var id string
		var n int
		if err = marks.Scan(&id, &n); err != nil {
			marks.Close()
			return s, err
		}
		if n >= 1 && n <= stepLimits[id] {
			s.Bookmarks[id] = n
		}
	}
	marks.Close()
	if err = marks.Err(); err != nil {
		return s, err
	}
	rows, err := a.db.Query("SELECT module,step FROM progress ORDER BY module,step")
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return s, err
		}
		s.Steps = append(s.Steps, fmt.Sprintf("%s-%d", id, n))
	}
	return s, rows.Err()
}

// Keep the return link across a rebuild. Only MarkStep changes completion.
func (a *App) RememberStep(id string, step int) error {
	if err := a.ready(); err != nil {
		return err
	}
	if !valid(id) || step < 1 || step > stepLimits[id] {
		return errModule
	}
	_, err := a.db.Exec("INSERT INTO lesson_bookmarks(module,step) VALUES(?,?) ON CONFLICT(module) DO UPDATE SET step=excluded.step", id, step)
	return err
}

func (a *App) MarkStep(id string, step int, done bool) error {
	if err := a.ready(); err != nil {
		return err
	}
	if !valid(id) || step < 1 || step > stepLimits[id] {
		return errModule
	}
	q := "INSERT OR IGNORE INTO progress(module,step) VALUES(?,?)"
	if !done {
		q = "DELETE FROM progress WHERE module=? AND step=?"
	}
	_, err := a.db.Exec(q, id, step)
	return err
}

// The student's first save writes an editable source file. Never overwrite another build.
func (a *App) CreateModule(id, prompt string, fields []string) (Blueprint, error) {
	b := Blueprint{1, id, strings.TrimSpace(prompt), fields}
	if err := a.ready(); err != nil {
		return b, err
	}
	if err := checkSpec(b); err != nil {
		return b, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return b, err
	}
	dir := filepath.Dir(a.specPath(id))
	if inf, err := os.Lstat(dir); err != nil || !inf.IsDir() || inf.Mode()&os.ModeSymlink != 0 {
		return b, errors.New("請確認模組資料夾存在且可寫入。")
	}
	dest := a.specPath(id)
	file, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return b, errors.New("這個模組已有設定，請重新載入。原有檔案已保留。")
	}
	if err != nil {
		return b, err
	}
	_, err = file.Write(append(data, '\n'))
	if e := file.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(dest)
	}
	return b, err
}

func (a *App) ListRecords(id string) ([]Record, error) {
	result := []Record{}
	if err := a.ready(); err != nil {
		return result, err
	}
	if !valid(id) {
		return result, errModule
	}
	rows, err := a.db.Query("SELECT row_id, content FROM prototype_rows WHERE module=? ORDER BY row_id DESC", id)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var r Record
		var data string
		if err = rows.Scan(&r.Key, &data); err != nil {
			return result, err
		}
		if err = json.Unmarshal([]byte(data), &r.Values); err != nil {
			return result, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (a *App) SaveRecord(id string, key int64, values map[string]string) error {
	if err := a.ready(); err != nil {
		return err
	}
	b, err := a.readSpec(id)
	if err != nil {
		return err
	}
	if key < 0 || len(values) != len(b.Fields) {
		return errors.New("欄位已異動，請重新載入。")
	}
	filled := false
	for _, f := range b.Fields {
		value, ok := values[f]
		if !ok || utf8.RuneCountInString(value) > 500 {
			return errors.New("欄位不符或內容超過 500 字。")
		}
		if strings.TrimSpace(value) != "" {
			filled = true
		}
	}
	if !filled {
		return errors.New("請至少填寫一個欄位。")
	}
	body, err := json.Marshal(values)
	if err != nil {
		return err
	}
	if key == 0 {
		_, err = a.db.Exec("INSERT INTO prototype_rows(module,content) VALUES(?,?)", id, string(body))
		return err
	}
	return one(a.db.Exec("UPDATE prototype_rows SET content=? WHERE module=? AND row_id=?", string(body), id, key))
}
func (a *App) DeleteRecord(id string, key int64) error {
	if err := a.ready(); err != nil {
		return err
	}
	if !valid(id) || key <= 0 {
		return errModule
	}
	return one(a.db.Exec("DELETE FROM prototype_rows WHERE module=? AND row_id=?", id, key))
}
func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("找不到這筆練習資料，請重新載入。")
	}
	return nil
}
