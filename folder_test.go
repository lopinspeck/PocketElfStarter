package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func previewFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestPreviewManifestFirst(t *testing.T) {
	dir := previewFixture(t, map[string]string{
		"module.json": "\ufeff" + `{"version":1,"id":"bank","prompt":"  建立表單  ","fields":["  銀行　","編號"],"extra":"忽略"}`,
		"README.md":   "其他文字",
		"壞檔.csv":      "\xff\n",
		"執行.js":       "ignored",
		"其他資料.xlsx":   "僅列檔名",
	})
	out, err := inspectFolder(dir, "bank")
	if err != nil || out.Prompt != "建立表單" || !slices.Equal(out.Fields, []string{"銀行", "編號"}) ||
		out.Name != filepath.Base(dir) || !strings.Contains(out.Source, "module.json") ||
		!slices.Contains(out.Files, "其他資料.xlsx") || slices.Contains(out.Files, "執行.js") {
		t.Fatalf("manifest: %+v, %v", out, err)
	}
	if _, err = inspectFolder(dir, "todo"); err == nil || !strings.Contains(err.Error(), "不符") {
		t.Fatalf("wrong module accepted: %v", err)
	}
}

func TestPreviewRejectsInvalidManifest(t *testing.T) {
	bad := []string{"{", strings.Repeat("x", previewMaxJSON+1)}
	for _, fields := range [][]string{nil, {}, {" "}, {"業務", " 業務 "}, {"控制\n字元"}, {"prototype"}, {strings.Repeat("字", 25)}, make([]string, 13)} {
		data, _ := json.Marshal(map[string]any{"version": 1, "id": "bank", "fields": fields, "prompt": "建立空白表單"})
		bad = append(bad, string(data))
	}
	for _, prompt := range []string{" ", strings.Repeat("問", 4001)} {
		data, _ := json.Marshal(map[string]any{"version": 1, "id": "bank", "fields": []string{"工作"}, "prompt": prompt})
		bad = append(bad, string(data))
	}
	for i, content := range bad {
		dir := previewFixture(t, map[string]string{"module.json": content, "提示詞.txt": "不得取代錯誤的設定"})
		if out, err := inspectFolder(dir, "bank"); err == nil || out.Prompt != "" || strings.Contains(err.Error(), dir) {
			t.Fatalf("invalid manifest %d: %+v, %v", i, out, err)
		}
	}
}

func TestPreviewCSVHeadersOnly(t *testing.T) {
	dir := previewFixture(t, map[string]string{
		"範例任務.csv": "\ufeff\"任務,說明\", 負責人 ,狀態\r\n絕不載入這一列,\xff,\x00\n",
		"提醒測試.csv": "其他表頭\n",
		"開發任務.md":  "\ufeff任務清單",
		"需求.md":    "其他說明",
	})
	out, err := inspectFolder(dir, "todo")
	if err != nil || out.Prompt != "任務清單" || !slices.Equal(out.Fields, []string{"任務,說明", "負責人", "狀態"}) ||
		!strings.Contains(out.Source, "範例任務.csv") || !strings.Contains(out.Source, "開發任務.md") {
		t.Fatalf("header with prompt: %+v, %v", out, err)
	}
	out, err = inspectFolder(previewFixture(t, map[string]string{"工作.CSV": "編號,工作"}), "todo")
	if err != nil || len(out.Fields) != 2 || out.Prompt == "" {
		t.Fatalf("header only: %+v, %v", out, err)
	}
}

func TestPreviewTextAndSubfolder(t *testing.T) {
	for _, child := range []string{"我的練習", "解壓縮後的教材"} {
		files := map[string]string{
			child + "/開發任務.md":       "\ufeff" + strings.Repeat("測", 4000) + "後半段",
			"白話提示詞.txt":              "外層文件",
			"node_modules/README.md": "不得載入",
			"credentials.csv":        "帳號,密碼",
			".secret/開發任務.md":        "不得載入",
			".env":                   "不要讀取",
			".隱藏.csv":                "不要讀取",
			"secret.txt":             "不要讀取",
			"自動執行.bat":               "不要讀取",
		}
		if child == "我的練習" {
			files["其他資料夾/README.md"] = "無關文件"
		}
		dir := previewFixture(t, files)
		out, err := inspectFolder(dir, "bank")
		if err != nil || out.Prompt != strings.Repeat("測", 4000) || !strings.Contains(out.Source, "節錄") ||
			out.Fields == nil || len(out.Fields) != 0 || !slices.Equal(out.Files, []string{"白話提示詞.txt", child + "/開發任務.md"}) {
			t.Fatalf("document: %v, %v, %v", out.Source, out.Files, err)
		}
	}
}

func TestPreviewEmptyAndUnsupported(t *testing.T) {
	for i, files := range []map[string]string{
		{}, {"資料.xlsx": "只列檔名"}, {"a/b/需求.md": "超過一層"}, {"README.md": "   "},
		{"提示詞.txt": "\xff"}, {"需求.md": "資料\x00"}, {"錯誤.csv": "\xff"},
		{"空白.csv": ""}, {"欄位.csv": "欄位,欄位"}, {"欄位.csv": "\"未結束\n明細資料\""},
		{"欄位.csv": strings.Repeat("x", 4097)}, {"run.ps1": "不執行", ".env.csv": "不載入"},
	} {
		dir := previewFixture(t, files)
		if _, err := inspectFolder(dir, "bank"); err == nil || strings.Contains(err.Error(), dir) {
			t.Fatalf("expected a safe error for input %d: %v", i, err)
		}
	}
}

type previewTestInfo struct {
	os.FileInfo
	flags uint32
}

func (p previewTestInfo) Sys() any {
	return &struct{ FileAttributes uint32 }{p.flags}
}

func TestPreviewSkipWindowsMetadata(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows file attributes only")
	}
	dir := previewFixture(t, map[string]string{"需求.md": "測試檔"})
	info, err := os.Stat(filepath.Join(dir, "需求.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, flags := range []uint32{0x2, 0x4, 0x400} {
		if !skipPreviewEntry(previewTestInfo{info, flags}) {
			t.Fatalf("accepted hidden, system or reparse-point attribute %#x", flags)
		}
	}
}

func TestPreviewBundledMaterials(t *testing.T) {
	for _, id := range []string{"bank", "veil", "todo", "line"} {
		out, err := inspectFolder(filepath.Join("materials", id), id)
		if err != nil || out.Prompt == "" || out.Name != id || len(out.Files) == 0 {
			t.Fatalf("preview %s: %v", id, err)
		}
		t.Logf("%s: %s, %d fields", id, out.Source, len(out.Fields))
	}
}

func TestPreviewSkipLinks(t *testing.T) {
	other := previewFixture(t, map[string]string{"開發任務.md": "外部文件"})
	dir := previewFixture(t, map[string]string{"需求.md": "正確文件"})
	if err := os.Symlink(filepath.Join(other, "開發任務.md"), filepath.Join(dir, "開發任務.md")); err != nil {
		t.Skipf("test account cannot create a symlink: %v", err)
	}
	out, err := inspectFolder(dir, "bank")
	if err != nil || out.Prompt != "正確文件" || len(out.Files) != 1 {
		t.Fatalf("link not skipped: %+v %v", out, err)
	}
}
