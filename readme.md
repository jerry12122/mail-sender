# Email Sender CLI 工具

中文 | [English](https://github.com/jerry12122/mail-sender/blob/main/Readme_en.md)

這是一個使用 SMTP 發送電子郵件的命令行工具。它支持從配置文件中讀取 SMTP 設置。

## 使用方法

1. 從 [Releases 頁面](https://github.com/jerry12122/mail-sender/releases)下載適用於您作業系統的最新版本並解壓縮。提供 Linux、macOS、Windows 的 amd64 與 arm64 版本，可用 `checksums.txt` 核對檔案。

   已安裝 Go 的話，也可以直接執行：
   ```
   go install github.com/jerry12122/mail-sender@latest
   ```
2. 查看幫助:
   ```
   ./mail-sender --help
   ```
3. 使用配置文件指定 SMTP 設置:
   
   `config.yaml` 文件的內容應該是:
   ```yaml
   smtp:
     host: smtp.example.com
     port: 587
     user: your-smtp-username
     password: your-smtp-password
     use_starttls: true
   ```
4. 使用以下命令發送電子郵件:
   ```
   ./mail-sender --config config.yaml --from sender@example.com --to recipient@example.com --subject "測試郵件" --body "這是一封測試郵件。"
   ```


## 設定說明

- 同一個設定的優先順序：命令行參數 > 環境變數 > 配置文件。
- 密碼建議放在環境變數 `MAIL_SENDER_PASSWORD`。寫在 `--password` 會留在命令紀錄中，也可能被同一台電腦的其他程式看到。
- 埠號 `465` 會直接使用 TLS 連線。其他埠號在伺服器支援 STARTTLS 時會自動加密。
- `use_starttls: true` 表示一定要加密，伺服器不支援 STARTTLS 時會停止寄送。
- 不設定使用者名稱時會略過登入，適用於不需驗證的內部郵件伺服器。
- 郵件為 UTF-8 純文字，一次寄給一位收件人。`--from` 和 `--to` 可以包含名稱，例如 `"小明 <user@example.com>"`。
- 寄送失敗時，錯誤訊息會輸出到 stderr，結束代碼為 `1`。

## 從原始碼構建

1. 安裝 Go 1.27 或更高版本。
2. Clone Repository 並 cd 到該目錄。
3. 構建程序:
   ```
   go build -o mail-sender
   ```

4. 編譯後的二進位制文件 `mail-sender` 將創建在當前目錄中。您可以使用上述"使用方法"部分中的相同命令運行它。

## 命令行參數

| 參數 | 縮寫 | 描述 |
| --- | --- | --- |
| `--config` | `-c` | 配置文件路徑 |
| `--host` | `-H` | SMTP 主機地址 |
| `--port` | `-P` | SMTP 埠號（`465` 使用 TLS） |
| `--user` | `-u` | SMTP 使用者名稱 |
| `--password` | `-p` | SMTP 密碼，建議改用環境變數 `MAIL_SENDER_PASSWORD` |
| `--from` | `-f` | 發件人電子郵件地址 |
| `--to` | `-t` | 收件人電子郵件地址 |
| `--subject` | `-s` | 電子郵件主題 |
| `--body` | `-b` | 電子郵件正文 |
| `--use-starttls` | - | 強制使用 STARTTLS 加密，不支援時停止寄送 |
| `--version` | `-v` | 顯示版本 |

## 開發

```
go test ./...
scripts/build.sh dev
```

`scripts/build.sh` 會將所有平台的壓縮檔輸出到 `dist/`。推送 `v1.2.3` 格式的 tag 後，GitHub Actions 會自動測試、編譯並發布。
