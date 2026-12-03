package gitx

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	maxFileBytes   = 1 << 20
	binarySniffLen = 8000
)

// Entry 是目录里的一个直接子项。Path 相对仓库根，用 / 分隔。
type Entry struct {
	Name    string
	Path    string
	IsDir   bool
	Ignored bool
}

// FileContent 是 ReadFile 的结果。二进制文件 Text 为空。
type FileContent struct {
	Text      string
	Size      int64
	Binary    bool
	Truncated bool
}

// ListDir 列出 rel 目录的直接子项：目录在前，同类按名字排序，跳过 .git。
// parentIgnored 为真时所有子项直接标为已忽略，不调用 git。
func (r *Repo) ListDir(rel string, parentIgnored bool) ([]Entry, error) {
	dir := filepath.Join(r.Root, filepath.FromSlash(rel))
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, de := range des {
		if de.Name() == ".git" {
			continue
		}
		isDir := de.IsDir()
		if de.Type()&os.ModeSymlink != 0 {
			if fi, err := os.Stat(filepath.Join(dir, de.Name())); err == nil {
				isDir = fi.IsDir()
			}
		}
		entries = append(entries, Entry{
			Name:    de.Name(),
			Path:    path.Join(rel, de.Name()),
			IsDir:   isDir,
			Ignored: parentIgnored,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Name < entries[j].Name
	})
	if parentIgnored || len(entries) == 0 {
		return entries, nil
	}
	ignored, err := r.ignoredSet(entries)
	if err != nil {
		return entries, nil // 子模块等目录里 check-ignore 会报错，列表照常返回、都不标忽略
	}
	for i := range entries {
		entries[i].Ignored = ignored[entries[i].Path]
	}
	return entries, nil
}

// ignoredSet 返回被 .gitignore 忽略的条目路径集合。
func (r *Repo) ignoredSet(entries []Entry) (map[string]bool, error) {
	var in bytes.Buffer
	for _, e := range entries {
		in.WriteString(e.Path)
		if e.IsDir {
			in.WriteByte('/') // 形如 node_modules/ 的仅匹配目录的规则需要结尾斜杠
		}
		in.WriteByte(0)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := runStdin(ctx, r.Root, &in, "check-ignore", "--stdin", "-z")
	if err != nil {
		// 退出码 1 表示一个都没命中
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			return nil, err
		}
	}
	set := map[string]bool{}
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			set[strings.TrimSuffix(p, "/")] = true
		}
	}
	return set, nil
}

// ReadFile 读取 rel 文件的前 1 MB。
func (r *Repo) ReadFile(rel string) (FileContent, error) {
	full := filepath.Join(r.Root, filepath.FromSlash(rel))
	fi, err := os.Stat(full)
	if err != nil {
		return FileContent{}, err
	}
	if !fi.Mode().IsRegular() {
		return FileContent{}, errors.New("not a regular file")
	}
	f, err := openNoBlock(full)
	if err != nil {
		return FileContent{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return FileContent{}, err
	}
	if !st.Mode().IsRegular() {
		return FileContent{}, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return FileContent{}, err
	}
	size := st.Size()
	if st2, err := f.Stat(); err == nil {
		size = st2.Size()
	}
	fc := FileContent{Size: max(size, int64(len(data)))}
	truncated := len(data) > maxFileBytes
	data = data[:min(len(data), maxFileBytes)]
	if bytes.IndexByte(data[:min(len(data), binarySniffLen)], 0) >= 0 {
		fc.Binary = true
		return fc, nil
	}
	fc.Text = string(data)
	fc.Truncated = truncated
	return fc, nil
}
