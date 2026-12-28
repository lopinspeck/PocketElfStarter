package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStudentProject(t *testing.T) {
	root := t.TempDir()
	db, err := openDB(root)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{dir: root, db: db}
	defer func() { a.db.Close() }()
	state, err := a.Workspace()
	if err != nil || len(state.Steps) != 0 || len(state.Modules) != 0 {
		t.Fatalf("new project: %v %v", state, err)
	}
	for id := range stepLimits {
		if err = os.MkdirAll(filepath.Join(root, "modules", id), 0700); err != nil {
			t.Fatal(err)
		}
		if _, err = a.CreateModule(id, "建立練習表", []string{"代號", "名稱"}); err != nil {
			t.Fatal(err)
		}
		if _, err = a.CreateModule(id, "取代設定", []string{"新名稱"}); err == nil {
			t.Fatal("module was overwritten")
		}
	}
	if _, err = a.CreateModule("../", "越界", []string{"x"}); err == nil {
		t.Fatal("bad id")
	}
	if err = a.MarkStep("line", 9, true); err == nil {
		t.Fatal("bad step")
	}
	if err = a.MarkStep("line", 8, true); err != nil {
		t.Fatal(err)
	}
	if err = a.SaveRecord("bank", 0, map[string]string{"代號": "00000000", "名稱": "虛構公司"}); err != nil {
		t.Fatal(err)
	}
	if err = a.SaveRecord("bank", 0, map[string]string{"代號": "", "名稱": ""}); err == nil {
		t.Fatal("empty row")
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	a.db, err = openDB(root)
	if err != nil {
		t.Fatal(err)
	}
	state, err = a.Workspace()
	if err != nil || len(state.Steps) != 1 || len(state.Modules) != 4 || state.Modules["bank"].Prompt != "建立練習表" {
		t.Fatalf("reopen: %v %v", state, err)
	}
	rows, err := a.ListRecords("bank")
	if err != nil || len(rows) != 1 || rows[0].Values["代號"] != "00000000" {
		t.Fatalf("reopen records: %v %v", rows, err)
	}
	r := rows[0]
	r.Values["名稱"] = "練習二"
	if err = a.SaveRecord("veil", r.Key, r.Values); err == nil {
		t.Fatal("cross-module overwrite")
	}
	if err = a.DeleteRecord("todo", r.Key); err == nil {
		t.Fatal("cross-module removal")
	}
	if err = a.SaveRecord("bank", r.Key, r.Values); err != nil {
		t.Fatal(err)
	}
	if err = a.DeleteRecord("bank", r.Key); err != nil {
		t.Fatal(err)
	}
	if rows, err = a.ListRecords("bank"); err != nil || len(rows) > 0 {
		t.Fatal("delete", err)
	}
}

func TestCourseKits(t *testing.T) {
	for id := range stepLimits {
		preview, err := inspectFolder(filepath.Join("materials", id), id)
		if err != nil {
			t.Fatal(err)
		}
		if err = checkSpec(Blueprint{1, id, preview.Prompt, preview.Fields}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBankSixStepUpgrade(t *testing.T) {
	root := t.TempDir()
	db, err := openDB(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DROP TABLE course_migrations; INSERT INTO progress VALUES ('bank',1),('bank',4),('veil',6)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openDB(root)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{dir: root, db: db}
	state, err := a.Workspace()
	if err != nil || len(state.Steps) != 3 || state.Steps[1] != "bank-6" || state.Steps[2] != "veil-6" {
		t.Fatal("old export should become step 6", state, err)
	}
	if a.MarkStep("bank", 7, true) == nil || a.MarkStep("bank", 4, true) != nil || a.MarkStep("bank", 5, true) != nil {
		t.Fatal("unexpected step limits")
	}
	db.Close()
	a.db, err = openDB(root)
	if err != nil {
		t.Fatal(err)
	}
	defer a.db.Close()
	s, err := a.Workspace()
	if err != nil || len(s.Steps) != 5 || s.Steps[1] != "bank-4" {
		t.Fatal("lost currency step on restart", s, err)
	}
}

func TestReturnToPromptAfterRebuild(t *testing.T) {
	dir := t.TempDir()
	db, err := openDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{db: db, dir: dir}
	defer func() { a.db.Close() }()
	if err := a.MarkStep("bank", 2, true); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 4} {
		if err := a.RememberStep("todo", n); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.RememberStep("line", 8); err != nil {
		t.Fatal(err)
	}
	if a.RememberStep("line", 9) == nil || a.RememberStep("unknown", 1) == nil {
		t.Fatal("accepted invalid lesson")
	}
	if err := a.db.Close(); err != nil {
		t.Fatal(err)
	}
	a.db, err = openDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	state, err := a.Workspace()
	if err != nil || state.Bookmarks["todo"] != 4 || state.Bookmarks["line"] != 8 || len(state.Steps) != 1 || state.Steps[0] != "bank-2" {
		t.Fatalf("bookmark disturbed progress: %+v, %v", state, err)
	}
	if err := a.MarkStep("todo", 4, true); err != nil {
		t.Fatal(err)
	}
	if err := a.MarkStep("todo", 4, false); err != nil {
		t.Fatal(err)
	}
	state, err = a.Workspace()
	if err != nil || state.Bookmarks["todo"] != 4 || len(state.Steps) != 1 {
		t.Fatalf("cancel completion: %+v, %v", state, err)
	}
}
