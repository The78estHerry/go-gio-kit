[繁體中文](CLAUDE.md) | [English](CLAUDE.en.md) | **日本語**

# CLAUDE.md — go-gio-kit

Claude 向けのプロジェクト説明です。このリポジトリは初日から GitHub で公開しているため、公開しても問題のない内容だけを記載します。

このファイルは翻訳版です。主版は `CLAUDE.md`（繁体字中国語）で、Claude Code が自動的に読み込むのはそのファイルだけです。3 つの版は同じコミットで更新してください。

## 目的

Gio に依存する再利用可能なパッケージ：`gioform`（TextField、SecretField、SelectField、Form、Theme）と `giowidget`（枠なし・最前面固定可・ドラッグ可能な小さなウィンドウ）。依存は `gioui.org` のみ。

最初の利用者は go-credential-porter。go-virtual-display も後でこれらのパッケージに切り替える。

## 設計方針

- パッケージは「トークン」や「仮想ディスプレイ」を知らない。業務上の文言はすべて呼び出し側から渡す。
- `internal/` は置かず、どのリポジトリからも import できるようにする。
- パッケージ名はすべて小文字の 1 単語。Gio 関連には `gio` の接頭辞を付け、Gio 自身のパッケージとの名前の衝突を避ける。
- このリポジトリ内のパッケージはまとめてリリースし、タグは通常の `v0.1.0` 形式。後でパッケージを独立した module に分けるときは、そのフォルダに go.mod を追加し、ambiguous import を避けるため直ちにルート module の新バージョンをリリースする。
- 機密内容を出力する API を追加しない。

## GitHub に関する決定

- **GitHub に関する決定**（2026-11-09）：公開の GitHub を主な開発場所とし（`github.com/The78estHerry/go-gio-kit`）、Gitea（`The78estWorld/go-gio-kit`）にも置いて両方にプッシュする。remote は `origin` が Gitea、`github` が GitHub。ブランチとタグは両方にプッシュし、リリースも両方で作成する（手順は `RELEASING.md`）。
- 準備済み：MIT LICENSE（The78ester）、`.gitignore`。
- テストとサンプルに本物の資格情報、アカウント、内部 URL を入れない（`example.com`、`your-name`、`test-token-not-real` を使う）。

## プラットフォーム

- Windows では CGO 不要。Gio は macOS と Linux で CGO が必要なため、GitHub Actions でビルドする。
- 現在は Windows でのみ実機テストを行う。macOS と Linux は「実装済み・未テスト」と表示し、プラットフォーム固有のファイルの先頭に `// Status: implemented, not yet tested on real hardware.` を書く。

## 言語の規則

- コードコメントと Godoc はすべて英語。
- PR の説明、issue の本文、コードレビューのコメントはすべて英語。
- コミットメッセージは 3 言語（英語が主、繁体字中国語が次、日本語が補足）。形式はグローバル CLAUDE.md の「Commit message language (all projects)」を参照。
- `README.md` が主版で繁体字中国語。`README.en.md`（英語）と `README.ja.md`（日本語）は同じコミットで同期する。`CLAUDE.md` の 3 つの版も同様。
- 開発者への返信は常に繁体字中国語。

## 進捗記録

- 2026-11-09：リポジトリの骨組みを作成（go.mod、LICENSE、.gitignore、3 言語版の CLAUDE.md）。
- 2026-11-09：アイコン決定（積み木 B3：GO・入力欄・小さなウィンドウ・パスワードの点・スピード線、`assets/icon.svg`、`assets/make-icon.ps1` で PNG に変換）。
- 2026-11-09 18:08：ハングアップ（Kernel-Power 41＋6008、BugCheck なし）。ここで `go vet`／`go test` を実行中、別プロジェクトで Tauri アプリをコンパイル中だった。熱やメモリ不足ではなく、ディスプレイドライバーのタイムアウト（LiveKernelEvent 141／117）が主な容疑。`gioform/`、`giowin/`、`go.mod`、`go.sum` は無事だったが未コミット。
- 2026-11-10：クラッシュ後に `go vet`、`go test -p 1 ./...`（Windows）と Linux／macOS のクロス vet（`gioform`、`giowin` のみ。`gioform/example` は `gioui.org/app` を使い、Linux では CGO が必要）を再実行し、すべて成功。giowin はウィンドウ破棄（`WM_NCDESTROY`）時に subclass の記録を消すようにした。gioform／giowin をコミット。次：M3 の仕上げ（実機で example を実行、README、v0.1.0 リリース）。
- 2026-11-10：**gioform の実機テスト合格**（ユーザーが example を操作）：Secret 欄は貼り付け可・コピー／切り取り不可・Show を押している間だけ表示；注音と日本語ローマ字（chi、tsu、kya、kitte）正常；必須と検証、Enter／Esc、ダーク／ライトとタイトルバー、日中文字の表示も正常。ユーザーの指摘により、NewSecret の確認欄を入力中に即時比較するようにした（入力途中は警告なし、異なれば即赤字、一致で match；`Labels.Match` を追加）。次：3 言語の README、その後 GitHub への初回 push と v0.1.0 リリース（ユーザーの同意が必要）。
- 2026-11-10：3 言語の README、`.github/FUNDING.yml`、`RELEASING.md`、CI（GitHub：Windows と macOS は全体をビルド、Linux は `gioform`、`giowin` のみ。`.gitea/workflows` は Linux のみで、Windows／macOS のジョブが NAS で待ち続けないようにする）。次：ユーザーの同意を得て GitHub へ初回 push（リポジトリ作成済み）、`v0.1.0` タグ、両方でリリース作成。
- 2026-11-10（中断点）：main と `v0.1.0` タグを GitHub（`github` remote 追加済み）と Gitea に push 済み。**次はここから**：`v0.1.0` の CI（GitHub 3 OS、Gitea Linux）を確認し、成功なら `RELEASING.md` の手順 6・7（両方でリリース、module proxy 確認）、失敗なら修正して `v0.1.1`（push 済みタグは動かさない）。
- 2026-11-10：**v0.1.0 をリリース**：GitHub 3 OS と Gitea の CI 成功、両方にリリース、module proxy から取得可能。次は M4 の giowidget（go-virtual-display から切り出し）。
- TODO：Gitea Actions は `8b2d4f9`、`8d2bc9d`（CLAUDE.md のみの変更）でジョブを作らず、`fe29bb3` だけ実行（main とタグで各 1 回）。GitHub はすべて実行。原因は未調査。
- 2026-11-11：`giowidget` を追加（go-virtual-display から切り出して層に分けた）：コアの `place.go`（既定の右下、`besideCursor`、`visibleEnough`、モニターが外されたときの `placer`）は `image.Rectangle` だけを使い、`screen` インターフェイスでプラットフォームに問い合わせる。単体テストは偽のモニター構成。Windows 実装（ツールウィンドウのスタイル、Windows 11 の角丸、`EnumDisplayMonitors` のコールバックは 1 つを共用）。他のプラットフォームは枠なしと最前面のみ。`giowidget/example` の実機テストはすべて合格（ユーザー操作、2 台目のモニターの取り外し／再接続、退避中のドラッグを含む）。CI の Linux 部分は `giowidget` も除外（`gioui.org/app` は CGO が必要）。次：go-virtual-display を新パッケージに切り替え、その後 2 つの kit をリリース。
- 2026-11-11：M6 の準備：gioform に `Choice` 欄を追加（ラジオボタン。`Field.Choices`／`Default`、選択に応じてフォームを変えるための `Form.Choice(key)`、`Option` 型）、example に「Service」の選択欄。giowin に desktop/userauth の親ウィンドウを返す `AuthWindow()` を追加（go-desktop-kit v0.3.0 に依存）。単体テスト成功、**選択欄はまだ実機で見ていない**（次回 example で確認）。
- 2026-11-11：gioform に `Select`（ドロップダウン）、`Combo`（入力できるドロップダウン）、`Duration`（時間。go-screen-burn-in-fixer と icon-theme-park の時間入力に倣う：◀ ▶ でよく使う値、値をクリックして入力、min／max、「?」ヘルプ）と選択肢の追加／削除（`Field.Add`／`Remove`、`Option.Fixed`、`CanRemove`、`ConfirmRemove`、`UndoRemove`、`AddExternal`。削除できないときはボタン全体が薄くなり ⚠ と理由を表示、アイコンは `Theme.Icons` で変更可）を追加。以前の `Field.Action` は `Add` に変更（未リリースのため互換性の問題なし）。純粋なロジック（`ParseDuration`、選択肢の絞り込み）に単体テストあり。**実機テストすべて成功**（使用者が example を操作、Choice 欄を含む）。修正したバグ：Gio のキーイベントは最初に読んだ側に渡り、フォームが先に全体の Esc を読んでいたため一覧に届かなかった。Esc を離すイベントでもフォームが取り消されていた（押下のみに変更）。次：go-gio-kit v0.3.0 をリリースし、その後 credential-porter の M6 GUI の骨組み。
- 2026-11-11：**v0.3.0 をリリース**（gioform の Select、Combo、Duration、選択肢の追加／削除、giowin の `AuthWindow`）：main とタグの CI（GitHub 3 プラットフォーム、Gitea）成功、両方に Release、module proxy で取得可。credential-porter は v0.3.0 を使用。
- 2026-11-19：gioform に `Form.SetDisabled`／`Disabled`／`Focus` を追加（無効な欄は全体が薄くなり、フォーカスも入力も受け付けず、欄の中に ⚠ と理由を表示。無効な欄がある間は送信できず、送信ボタンも薄くなりマウスを乗せると理由を表示）。単体テストあり（`input.Router` で Enter を送って確認）。credential-porter の App PIN ロック画面は実機テスト済み。未リリース（credential-porter は go.work でローカルを参照）。
- 2026-11-20：**v0.4.0 をリリース**（gioform の欄の無効化 `SetDisabled`／`Disabled`／`Focus`）：main とタグの CI（GitHub 3 プラットフォーム、Gitea）成功、両方に Release、module proxy で取得可。credential-porter は v0.4.0 を使用。
- 2026-11-21（一時停止）：gioform に `Option.Icon` を追加（`Icon` 型。Select 欄と Select／Combo の一覧でラベルの前に描く。文字色を受け取り、独自のブランド色も可）。単体テストあり、**実機ではまだ見ていない**（credential-porter の追加ページで GitHub、Gitea のアイコンに使用）。未リリース。
- 2026-12-01（一時停止）：`Option.Icon` は credential-porter の追加ページで実機確認済み（2026-11-22）。gioform に `Check` 欄を追加（`9c04496`：ラベルが右にあるチェックボックス。値は `CheckOn`／`CheckOff`。`Values.Checked`、`Form.Checked`。Required のチェックボックスはオンでないと送信できない）。単体テストあり、GitHub と Gitea の CI 成功。credential-porter の追加ページの「git でこのトークンを使う」で使用、実機で確認。**未リリース**：次の版（v0.5.0）に `Option.Icon` と `Check` を含め、credential-porter の進み具合に合わせてリリース。
- 2026-12-09：**v0.5.0 をリリース**（gioform の `Option.Icon` と `Check` 欄）：main とタグの CI（GitHub、Gitea）合格、両方に Release、module proxy で取得可能。credential-porter は v0.5.0 に移行済み。
- 2026-12-25：**v0.6.0 のリリース準備**（gioform の `Option.Actions`、`Field.AddInList`、`Field.Advanced`、`Form.SetHidden`、`Palette.Hint`）：credential-porter で実機確認済み、README を 3 言語で更新。`e34e334` の GitHub CI は Windows と Linux で成功。macOS は GitHub のランナー不足で 15 分待った後に取り消された（コードの問題ではない）ため、今回の push の CI が成功してからタグを付ける。
- 2026-12-25：**v0.6.0 をリリース**：main とタグの CI（GitHub 3 プラットフォーム、Gitea）合格、両方に Release、module proxy で取得可能。credential-porter は v0.6.0 に移行済み。
