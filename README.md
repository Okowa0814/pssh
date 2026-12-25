# pssh

在終端機裡列出 `~/.ssh/config` 的主機，選一台按 Enter 就連線。

- 左邊是主機清單，右邊是選中主機的設定：HostName、User、Port、IdentityFile、ProxyJump 和連接埠轉送。
- 設定由 `ssh -G` 解析，所以 `Host *` 和 `Match` 的結果和真正連線時一樣。
- 支援 `Include`，包含萬用字元、`~` 和 `${環境變數}`。
- 只讀取 SSH 設定，不會修改它，也不處理密碼。連線由系統的 `ssh` 負責。

## 安裝

需要 Go 1.27.5 以上和 OpenSSH。在這個資料夾執行：

```sh
go build -o ~/.local/bin/pssh .
```

`~/.local/bin` 要在 `PATH` 裡。

## 使用

```sh
pssh
```

| 按鍵 | 動作 |
|---|---|
| `Tab`、`↓` | 下一個 |
| `Shift+Tab`、`↑` | 上一個 |
| `Enter` | 連線 |
| `q`、`Esc`、`Ctrl+C` | 離開 |

清單只會列出明確的主機名稱，不含 `*`、`?`、`!` 這類樣式。例如：

```
Host web
    HostName 192.0.2.1
    User alice
```

連線結束後 pssh 也會結束，並傳回 `ssh` 的結束代碼。連線失敗時會留下錯誤訊息，按任意鍵回到面板；連線途中按 `Ctrl+C` 會直接回到面板。

視窗寬度不到 70 欄時，兩個面板改為上下排列。

## 檔案

| 路徑 | 用途 |
|---|---|
| `main.go` | 啟動，並在面板和連線之間切換 |
| `config.go` | 讀取 SSH 設定裡的主機名稱 |
| `resolve.go` | 用 `ssh -G` 取得主機的設定 |
| `ui.go` | 面板 |
| `connect.go` | 執行 `ssh` 並處理結束狀態 |

測試：`go test ./...`
