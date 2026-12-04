package ui

import (
	"os"
	"strings"
	"testing"
)

func TestLoadLayoutOldFileWithoutFilesKey(t *testing.T) {
	_ = newTestModel(t)
	p := layoutFile()
	if err := os.MkdirAll(p[:strings.LastIndex(p, string(os.PathSeparator))], 0o755); err != nil {
		t.Fatal(err)
	}
	old := `{"changes": {"wide": 0.4}, "graph": {"stack": 0.6}}`
	if err := os.WriteFile(p, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := loadLayout()
	if got[tabFiles] != (splitPref{}) {
		t.Fatalf("旧文件没有 files 键，文件页应是默认值：%+v", got[tabFiles])
	}
	if got[tabChanges].Wide != 0.4 || got[tabGraph].Stack != 0.6 {
		t.Fatalf("其它页的比例应保留：%+v", got)
	}
	m2 := New(t.TempDir(), Options{})
	if m2.split[tabFiles] != (splitPref{}) {
		t.Fatalf("启动后文件页应是默认比例：%+v", m2.split[tabFiles])
	}
}

func TestFilesSplitPersisted(t *testing.T) {
	m := newTestModel(t)
	m.tab = tabFiles
	m.setListW(50)
	want := m.split[tabFiles]
	if want.Wide == 0 {
		t.Fatal("setListW 后文件页应记下比例")
	}
	m.saveLayout()
	data, err := os.ReadFile(layoutFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"files"`) {
		t.Fatalf("layout.json 应含 files 键：%s", data)
	}
	got, _ := loadLayout()
	if got[tabFiles] != want {
		t.Fatalf("重新加载后文件页比例应一致：want %+v got %+v", want, got[tabFiles])
	}
	if got[tabChanges] != m.split[tabChanges] || got[tabGraph] != m.split[tabGraph] {
		t.Fatal("其它页比例不应受影响")
	}
}

func TestLayoutRatiosFollowTabNames(t *testing.T) {
	isolateConfig(t)
	p := layoutFile()
	if err := os.MkdirAll(p[:strings.LastIndex(p, string(os.PathSeparator))], 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"files": {"stack": 0.3}, "graph": {"stack": 0.7}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(t.TempDir(), Options{})
	if m.split[tabFiles].Stack != 0.3 || m.split[tabGraph].Stack != 0.7 || m.split[tabChanges] != (splitPref{}) {
		t.Fatalf("各页应读到自己的比例：files=%+v graph=%+v changes=%+v", m.split[tabFiles], m.split[tabGraph], m.split[tabChanges])
	}
}
