**繁體中文** | [English](CLAUDE.en.md) | [日本語](CLAUDE.ja.md)

# CLAUDE.md — go-gio-kit

給 Claude 的專案說明。這個 repo 從第一天起就在 GitHub 公開，內容只寫公開也沒關係的事。

本檔是主要版本，Claude Code 只會自動讀取這個檔案；`CLAUDE.en.md`（英文）與 `CLAUDE.ja.md`（日文）是翻譯，修改本檔時在同一個 commit 裡一起更新。

## 目的

依賴 Gio 的可重用套件：`gioform`（TextField、SecretField、SelectField、Form、Theme）與 `giowidget`（無邊框、可固定最上層、可拖曳的小視窗）。只依賴 `gioui.org`。

第一個使用者是 go-credential-porter；go-virtual-display 之後也改用這裡的套件。

## 設計原則

- 套件不知道「Token」或「虛擬螢幕」是什麼，任何業務文字都由呼叫端傳入。
- 不放 `internal/`，讓其他 repo 都能 import。
- 套件名稱全小寫、單一單字；Gio 相關的加 `gio` 前綴，避免和 Gio 自己的套件撞名。
- 同一個 repo 內的套件一起發佈版本，標籤是普通的 `v0.1.0`。某個套件之後要拆成獨立 module 時，在該資料夾加 go.mod，並立刻從根 module 發新版，避免 ambiguous import。
- 不得新增會輸出機密內容的 API。

## GitHub 決定

- **GitHub 決定**（2026-11-09）：GitHub 公開為主要開發位置（`github.com/The78estHerry/go-gio-kit`）；Gitea（`The78estWorld/go-gio-kit`）也保留一份，兩邊都推：remote `origin` 是 Gitea、`github` 是 GitHub，分支與 tag 兩邊都推，Release 兩邊都建（步驟見 `RELEASING.md`）。
- 已準備：MIT LICENSE（The78ester）、`.gitignore`。
- 測試與範例不放真實憑證、帳號或內部網址（用 `example.com`、`your-name`、`test-token-not-real`）。

## 平台

- Windows 免 CGO；Gio 在 macOS、Linux 需要 CGO，由 GitHub Actions 編譯。
- 目前只在 Windows 實機測試；macOS、Linux 標示「已實作、未測試」：平台專屬檔案開頭加 `// Status: implemented, not yet tested on real hardware.`。

## 語言規則

- 程式碼註解與 Godoc 一律用英文。
- PR 說明、issue 內容、程式碼審查留言一律用英文。
- commit 訊息三語：英文為主、繁體中文次之、日文為輔，格式見全域 CLAUDE.md 的「Commit message language (all projects)」。
- `README.md` 是主要版本，用繁體中文；`README.en.md`（英文）與 `README.ja.md`（日文）在同一個 commit 裡同步更新。`CLAUDE.md` 三個版本也一樣。
- 回覆開發者一律用繁體中文。

## 進度紀錄

- 2026-11-09：建立 repo 骨架（go.mod、LICENSE、.gitignore、CLAUDE.md 三語版本）。
- 2026-11-09：圖示定案（積木 B3：GO＋輸入框＋小視窗＋密碼點＋速度線，`assets/icon.svg`，`assets/make-icon.ps1` 轉 PNG）。
- 2026-11-09 18:08 當機（無 BugCheck，硬當機；Kernel-Power 41＋6008）：當時 go-credential-porter 的對話正在這裡跑 `go vet`／`go test -p 1 ./...` 與跨平台 vet，同時 icon-theme-park 在 cargo 編譯並啟動 Tauri 程式。當機前溫度 75°C、記憶體 46%，不是過熱或記憶體不足；開機後有多筆 LiveKernelEvent 141／117（顯示卡驅動程式逾時），顯示卡驅動是主要嫌疑。檢查結果：`gioform/`、`giowin/`、`go.mod`、`go.sum` 都完整（沒有截斷、gofmt 與 go vet 通過），仍未 commit。下次從：重跑 `go test -p 1 ./...`，確認後 commit gioform／giowin。
- 2026-11-10：當機後重跑 `go vet`、`go test -p 1 ./...`（Windows）與 Linux／macOS 交叉 vet（只檢查 `gioform`、`giowin`；`gioform/example` 用到 `gioui.org/app`，在 Linux 需要 CGO，不能交叉 vet），全部通過。giowin 補上視窗關閉（`WM_NCDESTROY`）時清除 subclass 紀錄。commit gioform／giowin。下一步：M3 收尾（實機跑範例、README、發佈 v0.1.0）。
- 2026-11-10：**gioform 實機測試通過**（使用者操作範例）：Secret 欄位可貼上、擋住複製／剪下、按住 Show 才顯示；注音與日文羅馬拼音（chi、tsu、kya、kitte）正常；必填與驗證、Enter／Esc、深淺色與標題列切換、中日文顯示都正常。依使用者回饋：NewSecret 的確認欄改成打字時即時比對（還沒打完不報錯，不一樣立刻紅字，一致顯示 match；新增 `Labels.Match`）。下一步：三語 README，之後第一次推上 GitHub 並發佈 v0.1.0（要使用者同意）。
- 2026-11-10：三語 README、`.github/FUNDING.yml`、`RELEASING.md`、CI（GitHub：Windows、macOS 編譯全部，Linux 只檢查 `gioform`、`giowin`；`.gitea/workflows` 只跑 Linux，避免 Windows／macOS 工作在 NAS 上一直排隊）。下一步：使用者同意後第一次推上 GitHub（repo 已建好），打 `v0.1.0` tag、兩邊建 Release。
- 2026-11-10（暫停點）：main 與 `v0.1.0` tag 已推上 GitHub（`github` remote 已加入）與 Gitea。**下次從這裡接續**：確認 `v0.1.0` 的 CI（GitHub 三平台、Gitea Linux），通過後照 `RELEASING.md` 第 6、7 步兩邊建 Release 並確認 module proxy；失敗則修正後發 `v0.1.1`（已推送的 tag 不可移動）。
- 2026-11-10：**v0.1.0 已發佈**：GitHub 三平台與 Gitea CI 通過，兩邊都有 Release，module proxy 可取得。下一步：M4 的 giowidget（從 go-virtual-display 抽出）。
- 待辦：Gitea Actions 對 `8b2d4f9`、`8d2bc9d`（只改 CLAUDE.md）沒有建立工作，只有 `fe29bb3` 跑了（main 與 tag 各一次）；GitHub 都有跑。原因未查。
- 2026-11-11：新增 `giowidget`（從 go-virtual-display 抽出並分層）：核心 `place.go`（預設右下角、`besideCursor`、`visibleEnough`、螢幕被拔掉時的 `placer`）只用 `image.Rectangle`，透過 `screen` 介面向平台要資料，單元測試用假的螢幕配置；Windows 實作（工具視窗樣式、Win11 圓角、`EnumDisplayMonitors` 共用一個 callback）；其他平台只有無邊框與最上層。`giowidget/example` 實機測試全部通過（使用者操作，含第二螢幕拔掉／接回、暫移中拖曳）。CI 的 Linux 部分改為也排除 `giowidget`（`gioui.org/app` 需要 CGO）。下一步：go-virtual-display 改用新套件，之後兩個 kit 發版。
- 2026-11-11：M6 準備：gioform 新增 `Choice` 欄位（單選按鈕，`Field.Choices`／`Default`、`Form.Choice(key)` 讓 App 依選擇調整表單；`Option` 型別），範例加上「Service」選擇欄；giowin 新增 `AuthWindow()`，產生 desktop/userauth 的擁有者視窗（依賴 go-desktop-kit v0.3.0）。單元測試通過，**選擇欄尚未實機看過**（下次開範例確認）。
- 2026-11-11：gioform 新增 `Select`（下拉選單）、`Combo`（可輸入的下拉）、`Duration`（時間，設計參考 go-screen-burn-in-fixer 與 icon-theme-park 的時間輸入：◀ ▶ 跳常用值、點數值直接輸入、min／max、「?」提示）與選項的新增／刪除（`Field.Add`／`Remove`、`Option.Fixed`、`CanRemove`、`ConfirmRemove`、`UndoRemove`、`AddExternal`；不能刪時按鈕整顆變淡並顯示 ⚠ 與原因，圖示可在 `Theme.Icons` 替換）。原本的 `Field.Action` 改成 `Add`（未發版，沒有相容問題）。純邏輯（`ParseDuration`、篩選選項）有單元測試。**實機測試全部通過**（使用者操作範例，含 Choice 欄）。修掉的 bug：Gio 的按鍵事件給第一個讀到的人，表單原本先讀全域 Esc，清單收不到；Esc 放開的事件也會取消表單（改成只認按下）。下一步：go-gio-kit 發 v0.3.0，之後 credential-porter 做 M6 GUI 骨架。
- 2026-11-11：**v0.3.0 已發佈**（gioform 的 Select、Combo、Duration、選項新增／刪除；giowin 的 `AuthWindow`）：main 與 tag 的 CI（GitHub 三平台、Gitea）都通過，兩邊都有 Release，module proxy 可取得。credential-porter 已改用 v0.3.0。
- 2026-11-19：gioform 新增 `Form.SetDisabled`／`Disabled`／`Focus`（停用欄位：整顆變淡、不能聚焦與輸入、框裡顯示 ⚠ 原因；有欄位停用時不能送出，送出鈕變淡並在滑鼠停留時顯示原因），有單元測試（用 `input.Router` 送 Enter 確認）。credential-porter 的 App PIN 鎖住畫面實機測試通過。尚未發版（credential-porter 目前用 go.work 指向本機）。
- 2026-11-20：**v0.4.0 已發佈**（gioform 的停用欄位 `SetDisabled`／`Disabled`／`Focus`）：main 與 tag 的 CI（GitHub 三平台、Gitea）都通過，兩邊都有 Release，module proxy 可取得。credential-porter 已改用 v0.4.0。
- 2026-11-21（暫停點）：gioform 新增 `Option.Icon`（`Icon` 型別，畫在 Select 欄與 Select／Combo 清單的標籤前，顏色用文字色，也可用自己的品牌色），有單元測試，**尚未實機看過**（credential-porter 的新增頁用它顯示 GitHub、Gitea 圖示）。未發版。
- 2026-12-01（暫停點）：`Option.Icon` 已在 credential-porter 的新增頁實機確認（2026-11-22）。gioform 新增 `Check` 欄位（`9c04496`：勾選框，標籤在框的右邊；值是 `CheckOn`／`CheckOff`；`Values.Checked`、`Form.Checked`；Required 的勾選框必須勾起才能送出），有單元測試，GitHub 與 Gitea CI 通過。credential-porter 新增頁的「讓 git 使用這個 Token」用它，實機看過。**未發版**：下一版（v0.5.0）會包含 `Option.Icon` 與 `Check`，發版時機跟著 credential-porter 的進度。
- 2026-12-09：**v0.5.0 已發佈**（gioform 的 `Option.Icon` 與 `Check` 欄位）：main 與 tag 的 CI（GitHub、Gitea）都通過，兩邊都有 Release，module proxy 可取得。credential-porter 已改用 v0.5.0。
- 2026-12-25：**準備發佈 v0.6.0**（gioform 的 `Option.Actions`、`Field.AddInList`、`Field.Advanced`、`Form.SetHidden`、`Palette.Hint`）：功能已在 credential-porter 實機確認，三語 README 已更新。`e34e334` 的 GitHub CI 在 Windows、Linux 通過，macOS 因為 GitHub 的機器不足、排隊 15 分鐘後被取消（不是程式問題），所以等這次推送的 CI 通過才打標籤。
- 2026-12-25：**v0.6.0 已發佈**：main 與 tag 的 CI（GitHub 三平台、Gitea）都通過，兩邊都有 Release，module proxy 可取得。credential-porter 已改用 v0.6.0。
