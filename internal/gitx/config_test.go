package gitx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func isolateGitConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	global := filepath.Join(home, "gitconfig")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "")
	// 全局配置被清空后，Linux/Windows 上产品代码执行的 git（如 tag -a）凑不出提交者身份
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
	return global
}

func openConfigRepo(t *testing.T) (*Repo, string, func(dir string, args ...string) string) {
	t.Helper()
	dir, git := initFilesRepo(t)
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r, dir, git
}

func TestReadIdentity_Layers(t *testing.T) {
	tests := []struct {
		name       string
		global     string
		local      string
		env        bool
		wantLocal  string
		wantGlobal string
		wantEff    string
		wantSource Source
	}{
		{"只有全局", "张三", "", false, "", "张三", "张三", SourceGlobal},
		{"仓库级覆盖全局", "张三", "Zhang San", false, "Zhang San", "张三", "Zhang San", SourceLocal},
		{"只有仓库级", "", "Zhang San", false, "Zhang San", "", "Zhang San", SourceLocal},
		{"环境变量注入归为其他", "", "", true, "", "", "ci@example.com", SourceOther},
		{"都没有", "", "", false, "", "", "", SourceNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			key := "user.name"
			if tt.env {
				key = "user.email"
				t.Setenv("GIT_CONFIG_COUNT", "1")
				t.Setenv("GIT_CONFIG_KEY_0", "user.email")
				t.Setenv("GIT_CONFIG_VALUE_0", "ci@example.com")
			}
			_, dir, git := openConfigRepo(t)
			if tt.global != "" {
				git(dir, "config", "--global", key, tt.global)
			}
			if tt.local != "" {
				git(dir, "config", "--local", key, tt.local)
			}
			name, email, err := ReadIdentity(dir, true)
			if err != nil {
				t.Fatalf("ReadIdentity: %v", err)
			}
			got := name
			if tt.env {
				got = email
			}
			if got.Local != tt.wantLocal || got.Global != tt.wantGlobal || got.Effective != tt.wantEff || got.Source != tt.wantSource {
				t.Errorf("got %+v; want local=%q global=%q eff=%q source=%v", got, tt.wantLocal, tt.wantGlobal, tt.wantEff, tt.wantSource)
			}
		})
	}
}

func TestReadIdentity_NameAndEmailIndependent(t *testing.T) {
	isolateGitConfig(t)
	_, dir, git := openConfigRepo(t)
	git(dir, "config", "--global", "user.name", "张三")
	git(dir, "config", "--local", "user.email", "z@example.com")
	name, email, err := ReadIdentity(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if name.Source != SourceGlobal || name.Effective != "张三" {
		t.Errorf("name: %+v", name)
	}
	if email.Source != SourceLocal || email.Effective != "z@example.com" || email.Global != "" {
		t.Errorf("email: %+v", email)
	}
}

func TestReadIdentity_NotInRepo(t *testing.T) {
	isolateGitConfig(t)
	if _, err := Open(t.TempDir()); err == nil {
		t.Skip("临时目录位于仓库内")
	}
	dir := t.TempDir()
	if err := SetConfig(dir, ScopeGlobal, "user.name", "张三"); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	name, email, err := ReadIdentity(dir, false)
	if err != nil {
		t.Fatalf("ReadIdentity: %v", err)
	}
	if name.Local != "" || name.Global != "张三" || name.Effective != "张三" || name.Source != SourceGlobal {
		t.Errorf("name: %+v", name)
	}
	if email.Global != "" || email.Effective != "" || email.Source != SourceNone {
		t.Errorf("email: %+v", email)
	}
}

func TestSetConfig_Write(t *testing.T) {
	tests := []struct {
		name  string
		scope Scope
		flag  string
	}{
		{"仓库级", ScopeLocal, "--local"},
		{"全局", ScopeGlobal, "--global"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			_, dir, git := openConfigRepo(t)
			git(dir, "config", tt.flag, "user.name", "旧值")
			if err := SetConfig(dir, tt.scope, "user.name", "新值"); err != nil {
				t.Fatalf("SetConfig: %v", err)
			}
			if got := strings.TrimSpace(git(dir, "config", tt.flag, "user.name")); got != "新值" {
				t.Errorf("got %q; want 新值", got)
			}
		})
	}
}

func TestSetConfig_EmptyValueDeletesLayer(t *testing.T) {
	tests := []struct {
		name   string
		scope  Scope
		flag   string
		preset bool
	}{
		{"删除仓库级", ScopeLocal, "--local", true},
		{"删除全局", ScopeGlobal, "--global", true},
		{"仓库级本来没设", ScopeLocal, "--local", false},
		{"全局本来没设", ScopeGlobal, "--global", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			_, dir, git := openConfigRepo(t)
			if tt.preset {
				git(dir, "config", tt.flag, "user.name", "旧值")
			}
			if err := SetConfig(dir, tt.scope, "user.name", ""); err != nil {
				t.Fatalf("SetConfig: %v", err)
			}
			if got := strings.TrimSpace(git(dir, "config", tt.flag, "--default", "", "user.name")); got != "" {
				t.Errorf("got %q; want 已删除", got)
			}
		})
	}
}

func TestSetConfig_EmptyValueKeepsOtherLayer(t *testing.T) {
	isolateGitConfig(t)
	_, dir, git := openConfigRepo(t)
	git(dir, "config", "--global", "user.name", "张三")
	git(dir, "config", "--local", "user.name", "Zhang San")
	if err := SetConfig(dir, ScopeLocal, "user.name", ""); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(dir, "config", "--global", "user.name")); got != "张三" {
		t.Errorf("全局被误删: %q", got)
	}
}

func userNameValues(git func(dir string, args ...string) string, dir, flag string) []string {
	var vals []string
	for _, line := range strings.Split(git(dir, "config", flag, "--list"), "\n") {
		if v, ok := strings.CutPrefix(line, "user.name="); ok {
			vals = append(vals, v)
		}
	}
	return vals
}

func TestSetConfig_MultiValueLayerWrite(t *testing.T) {
	tests := []struct {
		name  string
		scope Scope
		flag  string
	}{
		{"仓库级多行值写入后只剩一个", ScopeLocal, "--local"},
		{"全局多行值写入后只剩一个", ScopeGlobal, "--global"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			_, dir, git := openConfigRepo(t)
			git(dir, "config", tt.flag, "user.name", "a")
			git(dir, "config", tt.flag, "--add", "user.name", "b")
			if err := SetConfig(dir, tt.scope, "user.name", "z"); err != nil {
				t.Fatalf("SetConfig: %v", err)
			}
			if got := userNameValues(git, dir, tt.flag); len(got) != 1 || got[0] != "z" {
				t.Errorf("got %q; want [z]", got)
			}
		})
	}
}

func TestSetConfig_MultiValueLayerEmptyDeletesAll(t *testing.T) {
	tests := []struct {
		name  string
		scope Scope
		flag  string
	}{
		{"仓库级多行值全部删除", ScopeLocal, "--local"},
		{"全局多行值全部删除", ScopeGlobal, "--global"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			_, dir, git := openConfigRepo(t)
			git(dir, "config", tt.flag, "user.name", "a")
			git(dir, "config", tt.flag, "--add", "user.name", "b")
			if err := SetConfig(dir, tt.scope, "user.name", ""); err != nil {
				t.Fatalf("SetConfig: %v", err)
			}
			if got := userNameValues(git, dir, tt.flag); len(got) != 0 {
				t.Errorf("got %q; want 全部删除", got)
			}
		})
	}
}

func TestSetConfig_GlobalWriteFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows 不支持 chmod 目录只读")
	}
	if os.Geteuid() == 0 {
		t.Skip("root 不受权限限制")
	}
	home := t.TempDir()
	cfgDir := filepath.Join(home, "cfg")
	global := filepath.Join(cfgDir, "gitconfig")
	writeFile(t, global, []byte("[user]\n\tname = 张三\n"))
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "")
	if err := os.Chmod(cfgDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cfgDir, 0o755) })

	if err := SetConfig(t.TempDir(), ScopeGlobal, "user.name", "李四"); err == nil {
		t.Fatal("期望写失败返回错误")
	}
	data, err := os.ReadFile(global)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "张三") || strings.Contains(string(data), "李四") {
		t.Errorf("值应保持不变: %q", data)
	}
}

func TestSetConfig_GlobalOutsideRepo(t *testing.T) {
	global := isolateGitConfig(t)
	if _, err := Open(t.TempDir()); err == nil {
		t.Skip("临时目录位于仓库内")
	}
	dir := t.TempDir()
	if err := SetConfig(dir, ScopeGlobal, "user.email", "z@example.com"); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}
	data, err := os.ReadFile(global)
	if err != nil || !strings.Contains(string(data), "z@example.com") {
		t.Errorf("全局文件: %q, err=%v", data, err)
	}
}

func TestRemotes(t *testing.T) {
	tests := []struct {
		name string
		add  []Remote
		want []Remote
	}{
		{"没有远程", nil, nil},
		{"一个远程", []Remote{{"origin", "https://example.com/r.git"}}, []Remote{{"origin", "https://example.com/r.git"}}},
		{"带账号密码原样返回", []Remote{{"origin", "https://u:tok@example.com/r.git"}}, []Remote{{"origin", "https://u:tok@example.com/r.git"}}},
		{"多个远程按 git remote 顺序", []Remote{{"upstream", "https://example.com/u.git"}, {"origin", "https://example.com/o.git"}},
			[]Remote{{"origin", "https://example.com/o.git"}, {"upstream", "https://example.com/u.git"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			r, _, _ := openConfigRepo(t)
			for _, rm := range tt.add {
				if err := r.AddRemote(rm.Name, rm.URL); err != nil {
					t.Fatalf("AddRemote: %v", err)
				}
			}
			got, err := r.Remotes()
			if err != nil {
				t.Fatalf("Remotes: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v; want %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("[%d] got %+v; want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestAddRemote_InvalidName(t *testing.T) {
	isolateGitConfig(t)
	r, _, _ := openConfigRepo(t)
	err := r.AddRemote("bad name", "https://example.com/r.git")
	if err == nil {
		t.Fatal("期望返回错误")
	}
	if got, want := Describe(err), "fatal: 'bad name' is not a valid remote name"; got != want {
		t.Errorf("Describe = %q; want %q", got, want)
	}
}

func TestAddRemote_Duplicate(t *testing.T) {
	isolateGitConfig(t)
	r, _, _ := openConfigRepo(t)
	if err := r.AddRemote("origin", "https://example.com/a.git"); err != nil {
		t.Fatal(err)
	}
	err := r.AddRemote("origin", "https://example.com/b.git")
	if err == nil {
		t.Fatal("期望重名返回错误")
	}
	if got := Describe(err); !strings.Contains(got, "origin") || !strings.Contains(got, "already exists") {
		t.Errorf("Describe = %q", got)
	}
}

func TestSetRemoteURL(t *testing.T) {
	isolateGitConfig(t)
	r, dir, git := openConfigRepo(t)
	if err := r.AddRemote("origin", "https://example.com/old.git"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetRemoteURL("origin", "https://example.com/new.git"); err != nil {
		t.Fatalf("SetRemoteURL: %v", err)
	}
	if got := strings.TrimSpace(git(dir, "remote", "get-url", "origin")); got != "https://example.com/new.git" {
		t.Errorf("got %q", got)
	}
}

func TestSetRemoteURL_Missing(t *testing.T) {
	isolateGitConfig(t)
	r, _, _ := openConfigRepo(t)
	err := r.SetRemoteURL("nope", "https://example.com/x.git")
	if err == nil {
		t.Fatal("期望远程不存在时返回错误")
	}
	if got := Describe(err); !strings.Contains(got, "nope") {
		t.Errorf("Describe = %q", got)
	}
}

func TestRemoveRemote(t *testing.T) {
	isolateGitConfig(t)
	r, dir, git := openConfigRepo(t)
	git(dir, "commit", "-q", "--allow-empty", "-m", "init")
	if err := r.AddRemote("upstream", "https://example.com/u.git"); err != nil {
		t.Fatal(err)
	}
	git(dir, "update-ref", "refs/remotes/upstream/main", "HEAD")
	if err := r.RemoveRemote("upstream"); err != nil {
		t.Fatalf("RemoveRemote: %v", err)
	}
	if out := strings.TrimSpace(git(dir, "for-each-ref", "refs/remotes/upstream")); out != "" {
		t.Errorf("远程跟踪分支应一并删除: %q", out)
	}
	got, err := r.Remotes()
	if err != nil || len(got) != 0 {
		t.Errorf("Remotes = %+v, err=%v", got, err)
	}
}

func TestRemoveRemote_Missing(t *testing.T) {
	isolateGitConfig(t)
	r, _, _ := openConfigRepo(t)
	err := r.RemoveRemote("nope")
	if err == nil {
		t.Fatal("期望远程不存在时返回错误")
	}
	if got := Describe(err); !strings.Contains(got, "nope") {
		t.Errorf("Describe = %q", got)
	}
}

func TestReadIdentity_IncludedFileOverridesLayerValue(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, global, dir string, git func(dir string, args ...string) string, inc string)
		check func(t *testing.T, id Identity)
	}{
		{"全局被 includeIf 包含的文件覆盖", func(t *testing.T, global, dir string, git func(dir string, args ...string) string, inc string) {
			real, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			cfg := "[user]\n\temail = personal@x\n[includeIf \"gitdir:" + filepath.ToSlash(real) + "/\"]\n\tpath = " + filepath.ToSlash(inc) + "\n"
			writeFile(t, global, []byte(cfg))
		}, func(t *testing.T, id Identity) {
			if id.Global != "personal@x" {
				t.Errorf("Global = %q; want personal@x", id.Global)
			}
		}},
		{"仓库级被 include 的文件覆盖", func(t *testing.T, global, dir string, git func(dir string, args ...string) string, inc string) {
			git(dir, "config", "--local", "user.email", "local@x")
			git(dir, "config", "--local", "include.path", inc)
		}, func(t *testing.T, id Identity) {
			if id.Local != "local@x" {
				t.Errorf("Local = %q; want local@x", id.Local)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global := isolateGitConfig(t)
			_, dir, git := openConfigRepo(t)
			inc := filepath.Join(t.TempDir(), "work.inc")
			writeFile(t, inc, []byte("[user]\n\temail = work@x\n"))
			tt.setup(t, global, dir, git, inc)
			_, email, err := ReadIdentity(dir, true)
			if err != nil {
				t.Fatalf("ReadIdentity: %v", err)
			}
			if email.Effective != "work@x" || email.Source != SourceOther {
				t.Errorf("got %+v; want effective=work@x source=SourceOther", email)
			}
			tt.check(t, email)
		})
	}
}

func TestRemotes_FullWidthSpaceInName(t *testing.T) {
	isolateGitConfig(t)
	r, dir, git := openConfigRepo(t)
	const name = "team\u3000mirror"
	git(dir, "remote", "add", name, "https://example.com/m.git")
	got, err := r.Remotes()
	if err != nil {
		t.Fatalf("Remotes: %v", err)
	}
	if len(got) != 1 || got[0].Name != name || got[0].URL != "https://example.com/m.git" {
		t.Fatalf("got %+v; want one remote %q", got, name)
	}
}
