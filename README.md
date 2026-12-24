<p align="center"><img src="assets/icon-256.png" width="160" alt="go-gio-kit 圖示：積木組成的 GO 字樣、輸入框、小視窗與密碼圓點，左側有速度線"></p>

# go-gio-kit

**繁體中文** | [English](README.en.md) | [日本語](README.ja.md)

[![PayPal](https://img.shields.io/badge/PayPal-paypal.me%2FThe78ester-00457C?logo=paypal&logoColor=white)](https://paypal.me/The78ester) [![Ko-fi](https://img.shields.io/badge/Ko--fi-the78ester-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/the78ester)

💖 如果這個工具對你有幫助，歡迎透過 [PayPal](https://paypal.me/The78ester) 或 [Ko-fi](https://ko-fi.com/the78ester) 贊助支持開發。

[Gio](https://gioui.org) 桌面程式的可重用介面元件：可以安全輸入 Token 與密碼的表單、深淺色主題，以及 Gio 本身沒有處理的視窗修正（Windows 的日文輸入法、深色標題列）。

不依賴 GUI 的套件（系統保管庫、加密檔案、設定資料夾等）放在另一個 repo：[go-desktop-kit](https://github.com/The78estHerry/go-desktop-kit)。

## 套件

| 套件 | 用途 | 狀態 |
|---|---|---|
| `gioform` | 表單：一般文字欄、Secret 欄（Token、密碼）、NewSecret 欄（設定新密碼，含確認欄與強度提示）、Choice 欄（單選按鈕）、Select 欄（下拉選單）、Combo 欄（可輸入的下拉）、Duration 欄（時間）、Check 欄（勾選框）、選項圖示、清單列上的按鈕、可收起的進階欄位、選項的新增與刪除、驗證、深淺色主題 | v0.6.0 |
| `giowin` | 視窗修正：Windows 日文輸入法、深色標題列、讀取系統的深淺色設定、desktop/userauth 驗證畫面的擁有者視窗（`AuthWindow`） | v0.3.0 |
| `giowidget` | 桌面小工具視窗：無邊框、可固定最上層、拖曳背景移動、不出現在工作列；記住位置、移到游標旁，所在螢幕被拔掉時暫時移到主螢幕、接回後移回原位 | v0.2.0 |

## 安裝

```bash
go get github.com/The78estHerry/go-gio-kit@latest
```

需要 Gio v0.10.3。

## 使用範例

```go
th := gioform.NewTheme(gioform.System.Dark(systemDark))
form := gioform.New(th, []gioform.Field{
    {Key: "host", Label: "Server", Placeholder: "git.example.com",
        Required: true, Validate: gioform.Host("")},
    {Key: "user", Label: "User name", Placeholder: "your-name", Required: true},
    {Key: "token", Label: "Token", Type: gioform.Secret, Required: true, Trim: true},
})

var gw giowin.Window
for {
    e := w.Event()
    gw.HandleEvent(e) // 每個事件都要交給 giowin
    switch e := e.(type) {
    case app.FrameEvent:
        gtx := app.NewContext(&ops, e)
        form.Layout(gtx)
        if v, ok := form.Submitted(); ok {
            save(v.Text("host"), v.Text("user"), v.Secret("token").Bytes())
            v.Wipe() // 用完立刻清除
            form.Reset()
        }
        e.Frame(gtx.Ops)
    }
}
```

完整的範例（也是手動測試用的程式）在 [`gioform/example`](gioform/example/main.go)：

```bash
go run ./gioform/example
```

介面文字預設是英文，替換 `form.Labels`（型別 `gioform.Labels`）就能翻譯。

### 選擇與時間欄位

- **Select**：下拉選單，選項多時可捲動。焦點在欄位上時，上下鍵直接換選擇；Enter／空白鍵展開清單，Esc 只收起清單、不取消表單。
- **Combo**：可輸入的下拉。打字會篩選選項，按下鍵展開清單，也接受清單以外的文字。
- **Duration**：`◀ 5 min ▶` 在常用值之間跳；點數值可直接輸入 `90`（分鐘）、`10s`、`3m`、`2:30`、`1m30s`。可設定 `Min`、`Max`，超出範圍時提示；輸入格式說明收在「?」裡。`ParseDuration` 與 `FormatDuration` 也可以單獨使用。
- **Check**：勾選框，文字在框的右邊。值是 `CheckOn`／`CheckOff`，`Default: CheckOn` 一開始就勾起；`Required` 表示一定要勾（例如「我同意」）。`Form.Checked`、`Values.Checked` 讀取。
- **新增與刪除選項**：設定 `Field.Add`、`Field.Remove` 就會出現按鈕。Combo 的「＋」加入打的字；Select 的「＋」把欄位變成輸入框，按 Enter 加入（`AddExternal` 則改由 App 處理）。`Option.Fixed` 的選項永遠不能刪，`Field.CanRemove` 讓 App 依條件決定；不能刪時按鈕整顆變淡，滑鼠停在上面顯示警告圖示與原因（圖示可在 `Theme.Icons` 替換）。刪除前要不要確認（`ConfirmRemove`）、能不能復原（`UndoRemove`）由開發者決定。`Form.OptionsChanged` 回報變更，讓 App 儲存。
- **清單列上的按鈕**：`Option.Actions` 在打開的清單裡，替選項加上小按鈕（例如「編輯」「刪除」），按下時由 `Form.OptionActed` 回報，不改變欄位的值；`Disabled` 說明不能按的原因。`Field.AddInList` 把 Select 的新增按鈕（搭配 `AddExternal`）放在清單最後一列。
- **進階與隱藏的欄位**：`Field.Advanced` 的欄位先收在一列「進階設定」後面（`Labels.Advanced`），使用者打開或其中一欄有錯時才出現；`Form.AdvancedSummary` 可以說明收起來的欄位目前是什麼。`Form.SetHidden` 把暫時用不到的欄位拿出表單，保留打過的字，但不檢查也不送出。
- **空欄位的提示文字**：`Palette.Hint` 可以另外設定顏色，避免看起來像已經輸入的內容；沒設定時用 `Muted`。
- **停用欄位**：`Form.SetDisabled(key, 原因)` 讓欄位整顆變淡、不能聚焦也不能輸入，輸入框裡直接顯示警告圖示與原因（再呼叫一次可更新，例如倒數）；有欄位停用時表單送不出去，送出鈕也變淡並在滑鼠停留時顯示原因。原因傳空字串就恢復，`Form.Focus(key)` 可把游標移回該欄。

## 安全設計

- **Secret 欄位不能複製**：Gio 的編輯框就算開啟遮罩，Ctrl+C／Ctrl+X 仍會把原文放進剪貼簿；gioform 在編輯框處理之前把這兩個按鍵攔下來。貼上照常可用。
- **只在按住時顯示**：Secret 欄的 Show 按鈕放開就恢復遮罩。
- **取值是可清除的位元組**：`SecretValue.Wipe` 會把內容清成 0。Go 的字串無法清除，而 Gio 的編輯框內部用字串保存文字，所以只能盡量清除；機密請存在系統保管庫，不要長時間留在記憶體裡。
- **沒有任何會輸出機密的 API**：套件只把值交給呼叫端，不記錄也不印出。
- **新密碼可以用任何 Unicode**：強度以字元數計算，一句中文也可以是強密碼。確認欄在打字時即時比對。

## giowin 修正的問題

- **Windows 日文輸入法**：Gio v0.10.3 把 `GCS_DELTASTART`（變動的起點）當成組字起點，羅馬拼音的 `chi`、`tsu`、`kya`、`kitte` 等幾乎打不出來（注音不受影響）。giowin 在訊息交給 Gio 之前清掉這個旗標。上游修好後會移除這個修正。
- **深色標題列**：Windows 的標題列由系統繪製，`SetDarkTitleBar` 讓它跟著介面切換深淺色。
- **系統配色**：`SystemPrefersDark` 讀取 Windows、macOS 與 Linux（GNOME）的深淺色設定。

## 平台支援

目前只在 Windows 上實機測試；macOS 與 Linux 的程式已實作，但還沒有實機驗證，歡迎回報結果。

| 套件 | Windows | macOS | Linux |
|---|---|---|---|
| `gioform` | 實機測試 | 未測試 | 未測試 |
| `giowin` | 實機測試 | 已實作、未測試（只有讀取系統配色） | 已實作、未測試（只有讀取系統配色） |
| `giowidget` | 實機測試 | 已實作、未測試（無邊框與最上層；位置由視窗管理員決定） | 已實作、未測試（同左） |

## 授權

[MIT](LICENSE)。本軟體依現狀提供，不提供任何保證；使用造成的任何損害，作者不負責任。

如果這個工具對你有幫助，歡迎透過 [PayPal](https://paypal.me/The78ester) 或 [Ko-fi](https://ko-fi.com/the78ester) 贊助支持開發。
