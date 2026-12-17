package gitx

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Scope 是 git 配置的层。
type Scope int

const (
	ScopeLocal Scope = iota
	ScopeGlobal
)

// Source 是生效值来自哪一层。
type Source int

const (
	SourceNone Source = iota
	SourceLocal
	SourceGlobal
	SourceOther
)

// Identity 是一个配置键在各层的值。Effective 和 Source 由 git 自己判定。
type Identity struct {
	Local, Global, Effective string
	Source                   Source
}

// Remote 是一个远程及其地址。
type Remote struct {
	Name, URL string
}

func configCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

// configGet 执行一次 config 读取；退出码 1 表示键不存在，按空值处理。
func configGet(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := run(ctx, dir, append([]string{"config"}, args...)...)
	if err != nil {
		var ee interface{ ExitCode() int }
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSuffix(out, "\n"), nil
}

func readIdentity(ctx context.Context, dir string, inRepo bool, key string) (Identity, error) {
	var id Identity
	var err error
	if inRepo {
		if id.Local, err = configGet(ctx, dir, "--local", "--get", key); err != nil {
			return id, err
		}
	}
	if id.Global, err = configGet(ctx, dir, "--global", "--get", key); err != nil {
		return id, err
	}
	out, err := configGet(ctx, dir, "--show-scope", "--get", key)
	if err != nil {
		return id, err
	}
	if out == "" {
		return id, nil
	}
	scope, value, _ := strings.Cut(out, "\t")
	id.Effective = value
	switch {
	case scope == "local" && value == id.Local:
		id.Source = SourceLocal
	case scope == "global" && value == id.Global:
		id.Source = SourceGlobal
	default:
		id.Source = SourceOther
	}
	return id, nil
}

// ReadIdentity 读出 user.name 和 user.email；inRepo 为假时不读仓库级。
func ReadIdentity(dir string, inRepo bool) (name, email Identity, err error) {
	ctx, cancel := configCtx()
	defer cancel()
	if name, err = readIdentity(ctx, dir, inRepo, "user.name"); err != nil {
		return
	}
	email, err = readIdentity(ctx, dir, inRepo, "user.email")
	return
}

// SetConfig 把键写到指定层；value 为空时删除该层的键，本来就没有也算成功。
func SetConfig(dir string, scope Scope, key, value string) error {
	flag := "--local"
	if scope == ScopeGlobal {
		flag = "--global"
	}
	ctx, cancel := configCtx()
	defer cancel()
	if value != "" {
		_, err := run(ctx, dir, "config", flag, "--replace-all", key, value)
		return err
	}
	_, err := run(ctx, dir, "config", flag, "--unset-all", key)
	var ee interface{ ExitCode() int }
	if errors.As(err, &ee) && ee.ExitCode() == 5 {
		return nil
	}
	return err
}

// remoteNames 按行拆远程名；名字里可以有空格类字符。
func remoteNames(out string) []string {
	var names []string
	for _, n := range strings.Split(out, "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	return names
}

// Remotes 按 git remote 的顺序列出远程，地址取 get-url 的结果。
func (r *Repo) Remotes() ([]Remote, error) {
	out, err := r.git("remote")
	if err != nil {
		return nil, err
	}
	var remotes []Remote
	for _, name := range remoteNames(out) {
		url, err := r.git("remote", "get-url", name)
		if err != nil {
			return nil, err
		}
		remotes = append(remotes, Remote{Name: name, URL: strings.TrimSpace(url)})
	}
	return remotes, nil
}

// RemoteRawURL 返回配置里写的原样地址，不按 insteadOf 展开。
func (r *Repo) RemoteRawURL(name string) (string, error) {
	out, err := r.git("config", "--get-all", "remote."+name+".url")
	return firstLine(out), err
}

func (r *Repo) AddRemote(name, url string) error {
	_, err := r.git("remote", "add", name, url)
	return err
}

func (r *Repo) SetRemoteURL(name, url string) error {
	_, err := r.git("remote", "set-url", name, url)
	return err
}

func (r *Repo) RemoveRemote(name string) error {
	_, err := r.git("remote", "remove", name)
	return err
}
