<div align="center">

<img src="docs/logo.svg" width="112" alt="Gitpane logo">

<h1>Gitpane</h1>

<p><strong>いつでもターミナルで Git を確認</strong></p>

<p>軽量・高速・マウスで操作できる<br>シングルバイナリですぐ使える、macOS / Linux / Windows 対応</p>

[![Release](https://img.shields.io/github/v/release/0xBB2B/gitpane?style=flat-square&color=7aa2f7&label=release)](https://github.com/0xBB2B/gitpane/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/0xBB2B/gitpane/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/0xBB2B/gitpane/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/0xBB2B/gitpane?style=flat-square&color=00ADD8&logo=go&logoColor=white)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/0xBB2B/gitpane?style=flat-square)](https://goreportcard.com/report/github.com/0xBB2B/gitpane)
[![License](https://img.shields.io/github/license/0xBB2B/gitpane?style=flat-square&color=9ece6a)](LICENSE)

<p>
  <a href="README.md">简体中文</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.en.md">English</a> ·
  <b>日本語</b> ·
  <a href="README.ko.md">한국어</a>
</p>

<p>
  <a href="https://gitpane.0xbb.me/?lang=ja">公式サイト</a> ·
  <a href="#クイックスタート">クイックスタート</a> ·
  <a href="#機能">機能</a> ·
  <a href="#キー操作">キー操作</a> ·
  <a href="#よくある質問">よくある質問</a> ·
  <a href="#コントリビュート">コントリビュート</a>
</p>

<img src="docs/screenshots/ja/graph.png" alt="Gitpane のグラフ画面：左はレーン表示のコミットグラフ、右はファイルごとに折りたためるコミット詳細" width="900">

</div>

## 特長

- **ほぼすべてマウスで操作**：ファイルをクリックして diff を表示、`+` / `-` でステージ、フォルダをクリックして折りたたみ、ホイールで履歴をたどり、ボタンでブランチを切り替え、右クリックで操作メニュー。もちろんキーボードでも同じように速く操作できます。
- **本当に読みやすいコミットグラフ**：レーンの配置を独自に計算。1 コミット 1 行で、分岐やマージは同じ行の中で角丸の線でつながり、ブランチごとの色も変わりません。
- **ブランチ単位で履歴を見る**：ローカル・リモートのブランチを自由に複数選択し、気になるブランチだけをグラフに表示。スクロールすると自動で読み込み、最初のコミットまでたどれます。
- **コミット詳細は折りたたみ式**：ファイルごとに `+追加 -削除` 付きの 1 行。必要なファイルだけ開けるので、大きなコミットも全体像がひと目でわかります。
- **AI と一緒にコーディングするときに**：2 秒ごとに自動更新するので、Claude Code や Codex が何を変えたかすぐにわかります。画面分割の片側にパネルとして置いておくのに向いています。
- **5 つの表示言語**：简体中文・繁體中文・English・日本語・한국어。システムの言語から自動で選ばれ、手動でも指定できます。
- **邪魔をしない**：git のロックを取らず、パスワード入力で止まらず、必要なのはシステムの `git`（2.26 以降）だけです。

## クイックスタート

**macOS** · Homebrew

```bash
brew tap 0xBB2B/gitpane https://github.com/0xBB2B/gitpane
brew install 0xBB2B/gitpane/gitpane
```

**Windows** · Scoop

```powershell
scoop bucket add gitpane https://github.com/0xBB2B/gitpane
scoop install gitpane
```

**Linux / ソースから**

```bash
go install github.com/0xBB2B/gitpane@latest
```

[Releases](https://github.com/0xBB2B/gitpane/releases) から各プラットフォーム向けのアーカイブをダウンロードすることもできます。

あとは任意の Git リポジトリの中で実行するだけです：

```bash
gitpane
```

`?` ですべてのキー操作を表示、`q` で終了します。

## スクリーンショット

<table>
  <tr>
    <td width="60%"><img src="docs/screenshots/ja/changes.png" alt="変更画面：フォルダツリーと diff"></td>
    <td width="40%"><img src="docs/screenshots/ja/picker.png" alt="表示するブランチの選択画面"></td>
  </tr>
  <tr>
    <td align="center"><sub>変更：フォルダツリーでステージ / 解除、右側ですぐに diff を確認</sub></td>
    <td align="center"><sub>表示するブランチ：複数選択して、その履歴だけを表示（切り替えはしません）</sub></td>
  </tr>
</table>

## 使い方

```bash
gitpane                  # カレントディレクトリ
gitpane ~/code/foo       # ディレクトリを指定（リポジトリ内のどのサブディレクトリでも可）
gitpane --lang ja        # 表示言語：zh-CN / zh-TW / en / ja / ko
gitpane --depth 3        # リポジトリ外で起動したとき、3 階層下までリポジトリを探す（既定 2、0 で無効）
gitpane --layout stack   # 上下レイアウトに固定。wide で左右に固定
gitpane --embed          # パネルモード：q で終了せず、Ctrl+C 2 回で閉じる（画面分割ツールへの埋め込み用）
gitpane --version
```

幅が 100 桁以上のときはリストと詳細を左右に並べ、それより狭いと自動的に上下レイアウトになります。
中央の境界線（上下レイアウトでは詳細ペインのタイトルバー）をドラッグすると比率を変えられます。`<` `>` で微調整、`=` で既定に戻せます。比率はタブごとに保存され、次回の起動でも使われます。

## 機能

- **ファイル**：ワークツリーのディスク上の全ファイルをフォルダツリーで閲覧でき（`.gitignore` で無視されたものも薄く表示、`.git` は非表示）、フォルダは展開したときに読み込みます。
  ファイルを選ぶと右側に全文を行番号付きで表示します。Go・JavaScript・Python・Markdown など認識できる形式は構文ごとに色分けし、まずプレーンテキストで表示して、準備ができたらその場で色を付けます。バイナリファイルは表示せず、1 MB を超えるファイルは先頭 1 MB だけ表示します。2 秒ごとに自動更新し、スクロール位置はそのままです。右クリックで相対 / 絶対パスをコピーできます。
- **変更**：コンフリクト / ステージ済み / 変更の 3 グループをフォルダツリーで表示。各ファイルに `+追加 -削除` とステータス記号を表示します。
  ファイルをクリックで diff、右側の `+` / `-` でステージ / 解除、フォルダの `+` でフォルダごとステージ、グループ見出し右のボタンでまとめて操作できます。
  ステージ後はカーソルが自動で次のファイルに移ります。
- **diff**：独自に描画。新旧の行番号、追加 / 削除行の背景色、hunk の位置を表示し、見えている部分だけを描くので大きなファイルでも軽快です。
  長い行は既定で折り返して全文表示。`w` で切り詰め表示に切り替えられます（設定は保存）。
- **グラフ**：起動するとまずグラフ画面を開きます。独自のレーン配置で 1 コミット 1 行。分岐 / マージは `╭ ╮ ╰ ╯ ├ ┤ ┴ ┼` で同じ行の中でつながり、ブランチごとの色は固定です。
  白い点が HEAD、`○` がマージコミット（タイトルは控えめに表示）。HEAD / ローカルブランチ / リモートブランチ / タグは色分けされます。
  末尾までスクロールするとさらに読み込むので、履歴全体をたどれます。
- **ブランチの切り替え**：グラフ画面で `b`（または下部のオレンジ色の「⇄ ブランチ切替」）で切り替え画面を開き、クリックで `git switch` を実行、`/` で絞り込み。
  リモートブランチは同名のローカル追跡ブランチを自動作成。別のワークツリーでチェックアウト中のブランチはそのワークツリーへ。未コミットの変更が衝突するときはコミットか退避を促し、変更は失われません。
- **表示するブランチ**：既定ではすべてのブランチを表示。グラフ画面右上の青い「すべてのブランチ ▾」をクリックすると表示ブランチの選択画面が開き（変更できるのはここだけ）、
  ローカル / リモートのブランチを複数選んでその履歴だけを表示できます。「✕ すべて」で元に戻ります。この画面は表示するブランチを選ぶだけで、切り替えは `b` を使います。
- **コミット詳細**：コミットメッセージ + ファイルごとに 1 行（`+追加 -削除` 付き）。ファイル名をクリックすると変更を展開 / 折りたたみます。
  変更が 1 ファイルなら最初から展開、複数ファイルなら最初は折りたたみ。`z` または見出し右のボタンですべて展開 / 折りたたみます。
- **操作**：コミット、pull、push（アップストリームがなければ `-u origin HEAD` を自動設定）、fetch、タグ付け（グラフでコミットを選んで `T`、Enter で作成してプッシュ。push 時も新しいタグを一緒に送ります）、変更の破棄（2 回確認）、git init。
- **右クリックメニュー**：ファイルを右クリックでステージ / 解除、変更を破棄（メニュー内でもう一度クリックして確定）、相対 / 絶対パスをコピー。コミットを右クリックでその上のブランチやコミット自体（detached HEAD）に切り替え、タグを付ける、ハッシュやメッセージをコピー。右クリックが届かない端末では、下部の「⋯ その他」をクリックするか `m` キーで開けます。
- **git 設定**：`C`（またはステータスバーの「C 設定」をクリック）で設定画面を開き、ユーザー名・メール（リポジトリ単位とグローバルを分けて表示し、有効な方に印を付けます。空にして保存するとその層の設定を削除）の確認と変更、リモートの追加・URL 変更・削除（2 回確認、リモート追跡ブランチも一緒に削除）ができます。リポジトリの外ではグローバルのユーザー名とメールだけを表示します。リモートがなく、現在のブランチにも上流が設定されていないときは、push や pull で `C` で追加するよう案内します。
- **多言語**：简体中文・繁體中文・English・日本語・한국어 の UI に対応。
- **サブリポジトリ**：Git リポジトリではないフォルダ（たくさんのプロジェクトを置いたワークスペースなど）で起動すると、数階層下のサブフォルダからリポジトリを探します。
  1 つだけならそのまま開き、複数あれば選択画面（各リポジトリのブランチと変更数を表示、`/` で絞り込み）を表示します。あとは `o` キーか右上のリポジトリ名でいつでも切り替えられます。
- **ワークツリー**：`git worktree` で複数のブランチを並行して開発しているときは、ファイル画面・変更画面の右上に「ワークツリー：フォルダ名 ▾」が表示されます（`t` キーでも可）。
  すべてのワークツリーと変更数が一覧でき、切り替えるとそのワークツリーの未コミットの変更を表示・ステージ・コミットできます。グラフは共通なので、位置や絞り込みはそのままです。ファイル画面で切り替えるとファイル画面のままで、新しいワークツリーに同じパスのファイルがあればそのまま開きます。
- **選択してコピー**：どのペインでもドラッグで文字を選択でき、離すとコピーされます。選択は開始したペインの中だけで、diff からコードをコピーするときは行番号と `+` / `-` を除き、折り返した行は 1 行に戻します。
- 2 秒ごとに自動更新するので、ほかのツール（たとえばコードを書いている AI アシスタント）による変更もすぐに反映されます。

## キー操作

| キー | 動作 |
|---|---|
| `Tab` `1` `2` `3` | グラフ / 変更 / ファイルを切り替え |
| `j` `k` `↑` `↓` / `g` `G` | 移動 / 先頭・末尾へ |
| `スペース` | 現在の行をステージ / 解除 |
| `Enter` `←` `→` | フォルダを折りたたむ / 展開（ファイル上で `←` を押すと親フォルダへ） |
| `z` | 変更画面：すべてのフォルダを折りたたむ / 展開、グラフ画面：コミット詳細のファイルをすべて展開 / 折りたたみ |
| `b` | ブランチを切り替える（`git switch`。グラフ画面のみ。クリックか Enter で切り替え、`/` で絞り込み） |
| `o` | サブフォルダ内のリポジトリを切り替え（リポジトリ外で起動したとき。`/` で絞り込み、Enter で開く） |
| `t` | ワークツリー（git worktree）を切り替えて、それぞれのファイルと未コミットの変更を見る |
| `c` | コミット（下部の入力欄、Enter で確定、Esc でキャンセル） |
| `a` / `u` | すべてステージ / すべて解除 |
| `x` | 現在のファイルの変更を破棄（2 回押して確定） |
| `p` / `P` / `f` | pull / push / fetch |
| `T` | グラフで選んだコミットにタグを付ける（次のバージョンを提案、Tab で入力。Enter で作成してプッシュ） |
| `C` | git 設定の表示 / 編集（ユーザー名、メール、リモート） |
| `m` | 選択中の行の操作メニューを開く（右クリックと同じ） |
| `J` `K` | 詳細ペインをスクロール |
| `w` | 詳細ペインの長い行を折り返す / 切り詰める（設定は保存） |
| `<` `>` / `=` | リストと詳細の境界線を移動 / 既定に戻す |
| `r` | 今すぐ更新 |
| `?` | ヘルプ |
| `q` / `Ctrl+C` | 終了（`--embed` 時は Ctrl+C を 2 回） |

## 環境変数

| 変数 | 説明 |
|---|---|
| `GITPANE_LANG` | 表示言語：`zh-CN` / `zh-TW` / `en` / `ja` / `ko`（`--lang` が優先） |
| `GITPANE_DEPTH` | サブリポジトリを探す深さ。既定 `2`、`0` で無効（`--depth` が優先） |
| `GITPANE_THEME` | `dark` / `light`。背景色の自動判定がうまくいかないときに指定 |
| `GITPANE_NERD_FONT` | `1` にすると Nerd Font のファイル / フォルダ / ブランチアイコンを表示 |

## よくある質問

**画面の文字をコピーするには？**
マウスでドラッグして選択すると、離した時点でクリップボードにコピーされます（SSH 経由では端末の OSC 52 で手元にコピーされます。tmux 内では `set -g set-clipboard on` が必要です）。
Shift を押しながらドラッグ（iTerm2 は Option、macOS のターミナルは Fn）すると、端末標準の選択も使えます。

**表示言語を変えるには？**
既定ではシステムの言語に合わせます（`LC_ALL`・`LC_MESSAGES`・`LANG` の順に確認し、macOS と Windows ではシステム設定も参照）。判定できない場合は簡体字中国語になります。
言語を固定したい場合は、毎回 `--lang ja` を付けるか、シェルの設定ファイルに `export GITPANE_LANG=ja` を追加してください（Windows：`setx GITPANE_LANG ja`）。

**lazygit や tig との違いは？**
Gitpane はより軽量です。ステージ・コミット・diff の確認・履歴の閲覧といった日常の操作に絞り、マウスでの直接操作と読みやすいコミットグラフを重視しているので、画面分割の片側に常駐させておくのに向いています。インタラクティブ rebase や cherry-pick などの高度な操作には、引き続き lazygit がおすすめです。

**エディタや AI アシスタントと git のロックを取り合いませんか？**
取り合いません。Gitpane は `GIT_OPTIONAL_LOCKS=0` を設定してステータスを読むので、`index.lock` を占有しません。

**push / pull でパスワードが必要な場合は？**
Gitpane は `GIT_TERMINAL_PROMPT=0` を設定しているため、入力待ちで固まらずにエラーを表示します。SSH 鍵か credential helper を使ってください。

**macOS で「開発元を検証できません」と表示される？**
Homebrew でインストールした場合は自動で対処されます。手動でダウンロードしたバイナリの場合は、一度だけ `xattr -d com.apple.quarantine ./gitpane` を実行してください。

**Windows で表示が崩れる / マウスが効かない？**
[Windows Terminal](https://aka.ms/terminal) を使ってください。古い cmd コンソールはマウス入力と罫線文字のサポートが不十分です。

**配色がおかしい / アイコンを表示したい？**
`GITPANE_THEME=light|dark` で配色を指定できます。ターミナルで Nerd Font を使っている場合は、`GITPANE_NERD_FONT=1` でファイルアイコンを表示できます。

## プロジェクト構成

```
main.go                  コマンドライン引数、バージョン情報、言語の選択
docs/                    ロゴと各言語のスクリーンショット
.goreleaser.yaml         リリース設定（6 プラットフォームのビルド、Release、Homebrew cask、Scoop）
.github/workflows/
  ci.yml                 push / PR：3 つの OS でのテスト + リリースのリハーサル
  release.yml            v* タグの push：正式リリース
internal/i18n/           多言語化：言語の判定 + 各言語の翻訳テーブル（翻訳漏れはテストで検出）
internal/gitx/           git コマンドのラッパー（status、numstat、diff、コミット、リモート、ブランチ）
  graph.go               コミットグラフのレーン配置（ユニットテスト付き）
  discover.go            サブリポジトリの探索（ユニットテスト付き）
  worktree.go            ワークツリーの一覧（ユニットテスト付き）
  files.go               ディレクトリ一覧（無視されたものに印）とファイル読み込み（ユニットテスト付き）
internal/ui/
  model.go / update.go   状態、非同期読み込み、キーボード・マウス操作
  view.go                レイアウト（上下 / 左右）と描画。同じレイアウト関数でクリック判定も行う
  diffview.go            diff / コミット詳細 / グラフ行の解析と描画
  render.go              高速な着色（lipgloss.Render を経由せずスクロールを軽く）
  selection.go           ドラッグ選択とコピー（クリップボード / OSC 52）
  picker.go              ブランチ選択画面
  repos.go               リポジトリ選択画面と切り替え
  worktree.go            ワークツリー選択画面と切り替え
  config.go              git 設定画面：ユーザー名、メール、リモート
  split.go               リスト / 詳細の境界線のドラッグと保存
  tree.go                変更ファイル → 罫線付きのフォルダツリー
  files.go               ファイル画面：フォルダツリーとファイル内容
  theme.go               One Monokai / One Light のダーク / ライト配色、アイコン
```

## コントリビュート

Issue や Pull Request を歓迎します。

```bash
git clone https://github.com/0xBB2B/gitpane && cd gitpane
go test ./...        # ユニットテスト（グラフのレーン配置、制御文字の除去、翻訳の網羅性など）
go run . ~/some/repo # ローカルで実行
```

コミットメッセージは [Conventional Commits](https://www.conventionalcommits.org/ja/v1.0.0/)（`feat:`、`fix:`、`docs:` …）の形式でお願いします。リリースノートはこれをもとに自動生成されます。

**翻訳**：UI の文言はコード上では簡体字中国語の原文で書き、`i18n.T("…")` で囲んでいます。ほかの言語の訳文は `internal/i18n/catalog_*.go` にあります。
文言を追加したら `go test ./internal/i18n` で不足している翻訳が一覧表示されます。不自然な訳を見つけたら、ぜひ PR をお送りください。

## リリース（メンテナー向け）

リリースは GitHub Actions + [GoReleaser](https://goreleaser.com) で自動化されています。`v*` タグを push すると、
macOS / Linux / Windows × amd64 / arm64 の 6 種類をビルドして GitHub Release を作成し、
Homebrew cask をこのリポジトリの `Casks/` に、Scoop マニフェストを `bucket/` に書き込んで `main` にコミットします。

このリポジトリ自体が Homebrew tap と Scoop bucket を兼ねているので、別のリポジトリは不要です。cask とマニフェストは「リリース App」が `main` に push します。リリース App は自分で作成する GitHub App で、このリポジトリだけにインストールし、リポジトリ内容の読み書き権限だけを持ち、`main` のルールセットで唯一の除外対象になります。

### リリース App の設定（初回のみ）

1. GitHub で新しい App を作成します。権限は Repository permissions → Contents: Read and write だけ、webhook は不要（Active のチェックを外す）、インストールできるのは自分のアカウントだけにします。
2. App をこのリポジトリだけにインストールします。
3. 秘密鍵を生成し、リポジトリ secret `APP_PRIVATE_KEY` として保存します（`gh secret set APP_PRIVATE_KEY < 秘密鍵ファイル` が使えます）。保存したらローカルの秘密鍵ファイルは削除します。
4. App の Client ID をリポジトリ変数 `APP_CLIENT_ID` として保存します（`gh variable set APP_CLIENT_ID --body <Client ID>` が使えます）。
5. App を `main` のルールセット「main 合并前必须通过 CI」の除外対象に追加します（Settings → Rules → Rulesets → Bypass list、方式は Exempt）。

### 注意点

- リリースのたびにリリース App が `chore: …` コミットを 2 つ（Homebrew cask と Scoop マニフェストに 1 つずつ）`main` に push します。次に push する前に `git pull` してください。
- `main` には CI の通過を必須とするルールセットがあり、除外対象はリリース App だけです。リリース App を設定していないと、リリースはテストとビルドの前に失敗し、Release は作成されません。
- `Casks/` と `bucket/` は自動生成されるので、手で編集しないでください。

### リリース手順

```bash
git tag v0.1.0
git push origin v0.1.0
```

進行状況は Actions ページで確認できます。`-rc` / `-beta` などの接尾辞が付いたタグ（例：`v0.2.0-rc1`）は
プレリリースとして扱われ、brew / scoop には反映されません。

### ローカルでのリハーサル

```bash
goreleaser check                                       # 設定をチェック
goreleaser release --snapshot --clean --skip=publish   # dist/ に成果物を作るだけで公開はしない
```

## 謝辞

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) / [Lip Gloss](https://github.com/charmbracelet/lipgloss) / [Bubbles](https://github.com/charmbracelet/bubbles)：TUI フレームワーク
- [One Monokai](https://github.com/azemoh/vscode-one-monokai)・[One Light](https://github.com/atom/atom/tree/master/packages/one-light-syntax)：配色
- [GoReleaser](https://goreleaser.com)：クロスプラットフォームのリリース

## ライセンス

[MIT](LICENSE) © 0xBB2B
