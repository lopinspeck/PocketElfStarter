package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type FolderPreview struct {
	Name   string   `json:"name"`
	Files  []string `json:"files"`
	Prompt string   `json:"prompt"`
	Fields []string `json:"fields"`
	Source string   `json:"source"`
}

const (
	previewMaxEntries = 256
	previewMaxJSON    = 64 << 10
	previewMaxText    = 4000
)

// Only these filenames are treated as plain-language instructions. Attachments
// may be listed, but their contents are never read or passed to a renderer.
var previewDocs = []string{
	"開發任務.md", "需求.md", "提示詞.txt", "readme.md",
	"白話提示詞.txt", "操作步驟與提示詞.txt", "開發任務.txt", "需求.txt",
	"提示詞.md", "說明.md", "說明.txt", "先看這裡.txt", "readme.txt", "prompt.md", "prompt.txt",
}

func skipPreviewName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~") ||
		name == "node_modules" || name == "__macosx" || name == "vendor" ||
		!utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return true
	}
	for _, key := range []string{".env", "credential", "password", "passwd", "secret", "token", "api_key", "api-key", "apikey", "private_key", "金鑰", "密碼", "帳密", "憑證", "權杖"} {
		if strings.Contains(name, key) {
			return true
		}
	}
	return false
}

func skipPreviewEntry(info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
		return true
	}
	if runtime.GOOS == "windows" {
		// Windows exposes hidden, system and reparse-point attributes through
		// Win32FileAttributeData. Keep the reader usable on other platforms.
		attrs := reflect.Indirect(reflect.ValueOf(info.Sys())).FieldByName("FileAttributes")
		return attrs.IsValid() && attrs.Uint()&(0x2|0x4|0x400) != 0
	}
	return false
}

func previewEntries(root *os.Root, dir string) ([]string, string, error) {
	f, err := root.Open(dir)
	if err != nil {
		return nil, "", errors.New("無法開啟這個資料夾，請確認讀取權限。")
	}
	defer f.Close()
	entries, err := f.ReadDir(previewMaxEntries + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, "", errors.New("無法列出教材檔案，請重新選擇資料夾。")
	}
	if len(entries) > previewMaxEntries {
		return nil, "", fmt.Errorf("資料夾超過 %d 個項目，請改選只放練習教材的資料夾。", previewMaxEntries)
	}
	var files, subdirs []string
	for _, entry := range entries {
		name := entry.Name()
		if skipPreviewName(name) || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		rel := filepath.Join(dir, name)
		info, err := root.Lstat(rel)
		if err != nil || skipPreviewEntry(info) {
			continue
		}
		if info.IsDir() {
			subdirs = append(subdirs, name)
			continue
		}
		lower := strings.ToLower(name)
		switch filepath.Ext(lower) {
		case ".csv", ".png", ".jpg", ".jpeg", ".webp", ".pdf", ".xlsx", ".docx", ".md", ".txt":
		case ".json":
			if lower != "module.json" && lower != "模擬訊息.json" {
				continue
			}
		default:
			continue
		}
		files = append(files, filepath.ToSlash(rel))
	}
	if slices.Contains(subdirs, "我的練習") {
		return files, "我的練習", nil
	}
	if len(subdirs) == 1 {
		return files, subdirs[0], nil
	}
	return files, "", nil
}

func previewFields(fields []string) ([]string, error) {
	if len(fields) < 1 || len(fields) > 12 {
		return nil, errors.New("請提供 1 到 12 個欄名。")
	}
	seen := make(map[string]bool)
	for i, field := range fields {
		name := strings.TrimSpace(field)
		if name == "" || utf8.RuneCountInString(name) > 24 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return nil, fmt.Errorf("第 %d 個欄名請使用 1 到 24 個字，不能含換行或控制字元。", i+1)
		}
		if name == "__proto__" || name == "constructor" || name == "prototype" {
			return nil, fmt.Errorf("第 %d 個欄名是保留字，請改用其他名稱。", i+1)
		}
		if seen[name] {
			return nil, fmt.Errorf("第 %d 個欄名重複了，請改用不同的名稱。", i+1)
		}
		seen[name] = true
		fields[i] = name
	}
	return fields, nil
}

func previewModule(r io.Reader, id string, out *FolderPreview) error {
	raw, err := io.ReadAll(io.LimitReader(r, previewMaxJSON+1))
	if err != nil || len(raw) > previewMaxJSON {
		return errors.New("無法讀取 module.json，請確認檔案不超過 64 KB。")
	}
	var spec struct {
		Version int
		ID      string
		Prompt  string
		Fields  []string
	}
	if !utf8.Valid(raw) || json.Unmarshal(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")), &spec) != nil {
		return errors.New("module.json 格式錯誤，請確認檔案為 UTF-8，欄名以陣列列出。")
	}
	if spec.Version != 1 {
		return errors.New("目前只支援 version 為 1 的 module.json。")
	}
	if spec.ID != id || id == "" {
		return errors.New("module.json 的模組代號與目前單元不符，請改選對應教材。")
	}
	out.Prompt = strings.TrimSpace(spec.Prompt)
	if out.Prompt == "" || utf8.RuneCountInString(out.Prompt) > previewMaxText || strings.ContainsRune(out.Prompt, 0) {
		return errors.New("module.json 的提示詞請使用 1 到 4,000 個字。")
	}
	out.Fields, err = previewFields(spec.Fields)
	return err
}

func previewHeader(r io.Reader) ([]string, error) {
	// Only the first physical line reaches the CSV parser. A broken quote
	// cannot make later records part of a field name.
	line, err := bufio.NewReaderSize(r, 4096).ReadSlice('\n')
	if err != nil && err != io.EOF {
		return nil, errors.New("無法讀取 CSV 表頭，請確認第一列不超過 4 KB。")
	}
	if !utf8.Valid(line) {
		return nil, errors.New("CSV 表頭不是 UTF-8，請另存為 CSV UTF-8 再試一次。")
	}
	fields, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(line, []byte("\xef\xbb\xbf")))).Read()
	if err != nil {
		return nil, errors.New("CSV 第一列需要完整的欄名，請確認逗號與引號。")
	}
	return previewFields(fields)
}

func previewText(r io.Reader) (string, bool, error) {
	br := bufio.NewReader(r)
	if prefix, _ := br.Peek(3); bytes.Equal(prefix, []byte("\xef\xbb\xbf")) {
		_, _ = br.Discard(3)
	}
	var text strings.Builder
	for n := 0; ; n++ {
		ch, size, err := br.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil || (ch == utf8.RuneError && size == 1) || ch == 0 {
			return "", false, errors.New("教材說明需為 UTF-8 純文字，請確認檔案編碼。")
		}
		if n == previewMaxText {
			return strings.TrimSpace(text.String()), true, nil
		}
		text.WriteRune(ch)
	}
	return strings.TrimSpace(text.String()), false, nil
}

// inspectFolder reads only a manifest, CSV header and/or named instructions.
// The caller decides whether to create an empty module after showing the preview.
func inspectFolder(dir string, id string) (FolderPreview, error) {
	var empty FolderPreview
	if strings.TrimSpace(dir) == "" {
		return empty, errors.New("請選擇練習教材資料夾。")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return empty, errors.New("無法辨識教材資料夾位置。")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || skipPreviewEntry(info) || skipPreviewName(filepath.Base(dir)) {
		return empty, errors.New("請選擇可讀取的教材資料夾，不能選擇隱藏目錄或連結。")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return empty, errors.New("無法開啟教材資料夾，請確認讀取權限。")
	}
	defer root.Close()
	files, sub, err := previewEntries(root, ".")
	if err != nil {
		return empty, err
	}
	slices.Sort(files)
	if sub != "" && !slices.ContainsFunc(files, func(path string) bool { return strings.EqualFold(path, "module.json") }) {
		more, _, err := previewEntries(root, sub)
		if err != nil {
			return empty, err
		}
		slices.Sort(more)
		files = append(files, more...)
	}
	out := FolderPreview{Name: filepath.Base(dir), Files: files, Fields: []string{}}
	var manifest, header, doc string
	docRank := len(previewDocs)
	for _, rel := range files {
		name := strings.ToLower(filepath.Base(rel))
		switch {
		case name == "module.json" && manifest == "":
			manifest = rel
		case strings.HasSuffix(name, ".csv"):
			if header == "" || name == "範例任務.csv" {
				header = rel
			}
		default:
			if rank := slices.Index(previewDocs, name); rank >= 0 && rank < docRank {
				doc, docRank = rel, rank
			}
		}
	}
	if manifest == "" && header == "" && doc == "" {
		return empty, errors.New("資料夾是空的或沒有支援的教材。請選擇含 module.json、UTF-8 CSV、開發任務.md、需求.md、提示詞.txt 或 README.md 的資料夾。")
	}
	open := func(rel string) (*os.File, error) {
		f, err := root.Open(filepath.FromSlash(rel))
		if err != nil {
			return nil, fmt.Errorf("無法開啟「%s」，請確認檔案仍在原處。", rel)
		}
		return f, nil
	}
	if manifest != "" {
		f, err := open(manifest)
		if err != nil {
			return empty, err
		}
		defer f.Close()
		if err := previewModule(f, id, &out); err != nil {
			return empty, fmt.Errorf("「%s」%w", manifest, err)
		}
		out.Source = "模組設定「" + manifest + "」"
		return out, nil
	}
	var sources []string
	if header != "" {
		f, err := open(header)
		if err != nil {
			return empty, err
		}
		defer f.Close()
		out.Fields, err = previewHeader(f)
		if err != nil {
			return empty, fmt.Errorf("「%s」%w", header, err)
		}
		sources = append(sources, "CSV 欄名「"+header+"」")
	}
	if doc != "" {
		f, err := open(doc)
		if err != nil {
			return empty, err
		}
		defer f.Close()
		var clipped bool
		out.Prompt, clipped, err = previewText(f)
		if err != nil {
			return empty, fmt.Errorf("「%s」%w", doc, err)
		}
		if out.Prompt != "" {
			label := "教材說明「" + doc + "」"
			if clipped {
				label += "（節錄前 4,000 字）"
			}
			sources = append(sources, label)
		}
	}
	if out.Prompt == "" {
		if len(out.Fields) == 0 {
			return empty, errors.New("教材說明是空白的，請先填入想要的功能或選擇其他資料夾。")
		}
		out.Prompt = "請依照 CSV 的欄名建立空白表單，讓我能新增、修改和查詢紀錄。"
	}
	out.Source = strings.Join(sources, "、")
	return out, nil
}
