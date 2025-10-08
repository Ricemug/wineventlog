# 貢獻指南

[English](CONTRIBUTING.md) | [繁體中文](CONTRIBUTING.zh-TW.md) | [简体中文](CONTRIBUTING.zh-CN.md)

感謝您對 wineventlog 函式庫的貢獻興趣!我們歡迎社群的貢獻,並感謝您協助讓這個專案變得更好。

## 目錄

- [行為準則](#行為準則)
- [如何貢獻](#如何貢獻)
- [開發環境設定](#開發環境設定)
- [程式碼風格指南](#程式碼風格指南)
- [測試要求](#測試要求)
- [提交 Pull Request 流程](#提交-pull-request-流程)
- [回報錯誤](#回報錯誤)
- [功能建議](#功能建議)
- [聯絡資訊](#聯絡資訊)

## 行為準則

本專案遵守行為準則,所有貢獻者都應遵守。請在與其他社群成員的所有互動中保持尊重和建設性。

## 如何貢獻

您可以透過以下幾種方式為本專案做出貢獻:

1. **回報錯誤** - 協助我們識別和修復問題
2. **建議功能** - 分享新功能的想法
3. **提交 Pull Request** - 貢獻程式碼改進
4. **改善文件** - 協助讓文件更清晰、更全面
5. **編寫測試** - 增加測試覆蓋率和可靠性
6. **分享回饋** - 讓我們知道您如何使用這個函式庫

## 開發環境設定

### 前置要求

- **作業系統**: Windows(完整功能需要)
- **Go 版本**: 1.21 或更高版本
- **Git**: 版本控制
- **管理員權限**: 測試某些功能時需要(例如存取安全性記錄檔)

### 設定步驟

1. **Fork 此儲存庫** 在 GitHub 上

2. **複製您的 Fork**:
   ```bash
   git clone https://github.com/YOUR_USERNAME/wineventlog.git
   cd wineventlog
   ```

3. **新增 upstream 遠端儲存庫**:
   ```bash
   git remote add upstream https://github.com/Ricemug/wineventlog.git
   ```

4. **安裝相依套件**:
   ```bash
   go mod download
   ```

5. **驗證設定**:
   ```bash
   go test ./...
   ```

### 建置專案

```bash
# 建置函式庫
go build ./...

# 執行測試
go test ./...

# 執行測試並顯示詳細輸出
go test -v ./...

# 執行測試並顯示覆蓋率
go test -cover ./...
```

## 程式碼風格指南

### Go 慣例

本專案遵循標準的 Go 慣例和習慣用法:

1. **使用 `gofmt`** - 所有程式碼必須使用 `gofmt` 格式化:
   ```bash
   gofmt -w .
   ```

2. **執行 `go vet`** - 檢查常見錯誤:
   ```bash
   go vet ./...
   ```

3. **遵循 Effective Go** - 遵守 [Effective Go](https://golang.org/doc/effective_go) 的指南

### 具體指南

1. **命名慣例**:
   - 使用描述性的變數、函式和類型名稱
   - 遵循 Go 命名慣例(例如 `EventID` 而非 `eventId`)
   - 未匯出的名稱使用駝峰式命名法,匯出的名稱使用帕斯卡命名法

2. **錯誤處理**:
   - 總是檢查並處理錯誤
   - 回傳錯誤而不是觸發 panic
   - 提供有意義的錯誤訊息
   - 範例:
     ```go
     if err != nil {
         return fmt.Errorf("failed to read event: %w", err)
     }
     ```

3. **註解**:
   - 為所有匯出的類型、函式和方法新增 godoc 註解
   - 註解以被描述項目的名稱開頭
   - 範例:
     ```go
     // Event 代表一個 Windows 事件記錄檔事件及其所有屬性。
     type Event struct {
         // ...
     }
     ```

4. **資源管理**:
   - 總是正確關閉 Windows 控制代碼
   - 使用 `defer` 進行清理操作
   - 範例:
     ```go
     func NewQuery(channel string) (*Query, error) {
         // ... 建立查詢
         // 確保使用 Close() 清理
         return query, nil
     }
     ```

5. **執行緒安全**:
   - 記錄執行緒安全特性
   - 必要時使用互斥鎖
   - 避免全域可變狀態

6. **Windows API 整合**:
   - 使用來自 Windows API 的有意義的常數名稱
   - 新增參考官方 Microsoft 文件的註解
   - 將平台特定的程式碼保留在 `*_windows.go` 檔案中

## 測試要求

### 編寫測試

1. **測試覆蓋率**:
   - 力求新程式碼的高測試覆蓋率
   - 包含正面和負面測試案例
   - 測試邊界情況和錯誤條件

2. **測試結構**:
   - 適當時使用表格驅動測試
   - 保持測試專注和獨立
   - 使用描述性的測試名稱(例如 `TestEvent_GetEventData_Success`)

3. **測試範例**:
   ```go
   func TestEvent_GetEventData(t *testing.T) {
       // 設定
       event := createTestEvent(t)
       defer event.Close()

       // 執行
       data, err := event.GetEventData()

       // 驗證
       if err != nil {
           t.Fatalf("unexpected error: %v", err)
       }
       if len(data) == 0 {
           t.Error("expected non-empty event data")
       }
   }
   ```

### 執行測試

```bash
# 執行所有測試
go test ./...

# 執行測試並顯示詳細輸出
go test -v ./...

# 執行測試並顯示覆蓋率報告
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 執行特定測試
go test -v -run TestEventName ./...
```

### 管理員權限

某些測試需要管理員權限才能存取特定事件記錄檔(例如安全性記錄檔)。執行這些測試時:

```bash
# 以管理員身分執行(PowerShell)
# 右鍵點擊 PowerShell,選擇「以系統管理員身分執行」
go test ./...
```

## 提交 Pull Request 流程

### 提交前

1. **建立功能分支**:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **進行變更**:
   - 編寫清晰、專注的提交
   - 遵循程式碼風格指南
   - 為新功能新增測試
   - 必要時更新文件

3. **測試您的變更**:
   ```bash
   go test ./...
   go vet ./...
   gofmt -w .
   ```

4. **提交您的變更**:
   ```bash
   git add .
   git commit -m "Add: 簡短描述變更內容"
   ```

   使用傳統的提交訊息格式:
   - `Add: ...` 用於新功能
   - `Fix: ...` 用於錯誤修復
   - `Update: ...` 用於更新現有功能
   - `Docs: ...` 用於文件變更
   - `Test: ...` 用於測試變更

5. **推送到您的 Fork**:
   ```bash
   git push origin feature/your-feature-name
   ```

### 提交 Pull Request

1. **建立 Pull Request** 在 GitHub 上從您的 Fork 到主要儲存庫

2. **PR 描述** 應包含:
   - 清楚描述進行了哪些變更
   - 變更的動機
   - 任何相關的問題編號(例如「Fixes #123」)
   - 執行的測試
   - 重大變更(如果有)

3. **PR 範本**:
   ```markdown
   ## 描述
   變更的簡短描述

   ## 動機
   為什麼需要這些變更?

   ## 變更內容
   - 具體變更列表

   ## 測試
   - 如何測試?
   - 新增了哪些測試案例?

   ## 重大變更
   - 是否有重大變更?(是/否)
   - 如果有,請描述遷移路徑

   ## 相關問題
   Fixes #issue_number
   ```

### 審查流程

1. 維護者將審查您的 PR
2. 處理任何回饋或要求的變更
3. 一旦獲得批准,您的 PR 將被合併

### 合併後

1. **更新您的本地儲存庫**:
   ```bash
   git checkout main
   git pull upstream main
   ```

2. **刪除功能分支**(可選):
   ```bash
   git branch -d feature/your-feature-name
   ```

## 回報錯誤

回報錯誤時,請包含:

1. **清楚的標題** - 問題的簡短描述
2. **環境**:
   - Go 版本(`go version`)
   - Windows 版本
   - 函式庫版本
3. **重現步驟**:
   - 最小化的程式碼範例
   - 觸發錯誤的確切步驟
4. **預期行為** - 應該發生什麼
5. **實際行為** - 實際發生什麼
6. **錯誤訊息** - 完整的錯誤輸出
7. **其他背景資訊** - 截圖、日誌等

### 錯誤回報範本

```markdown
**環境**
- Go 版本:
- Windows 版本:
- 函式庫版本:

**描述**
錯誤的清楚描述

**重現步驟**
1. 步驟一
2. 步驟二
3. ...

**預期行為**
應該發生什麼

**實際行為**
實際發生什麼

**錯誤訊息**
```
在此貼上錯誤訊息
```

**其他背景資訊**
任何其他相關資訊
```

## 功能建議

我們歡迎功能建議!提出新功能時:

1. **檢查現有問題** - 確保尚未被建議
2. **描述功能** - 清楚解釋您想要什麼
3. **提供使用案例** - 為什麼需要此功能?
4. **範例 API** - 使用者將如何與此功能互動?
5. **實作想法** - 對如何實作的任何想法?

### 功能請求範本

```markdown
**功能描述**
提議功能的清楚描述

**使用案例**
- 使用案例 1
- 使用案例 2

**提議的 API**
```go
// 如何使用該功能的範例
```

**優點**
為什麼此功能有價值

**可能的實作**
實作的想法(如果有)
```

## 聯絡資訊

- **GitHub Issues**: [https://github.com/Ricemug/wineventlog/issues](https://github.com/Ricemug/wineventlog/issues)
- **GitHub Discussions**: 用於問題和一般討論
- **文件**: [https://pkg.go.dev/github.com/Ricemug/wineventlog](https://pkg.go.dev/github.com/Ricemug/wineventlog)

## 資源

- [Go 文件](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Windows Event Log API](https://docs.microsoft.com/en-us/windows/win32/wes/windows-event-log)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## 授權

透過為本專案做出貢獻,您同意您的貢獻將依據 MIT 授權進行授權。

---

## 贊助

如果您覺得這個專案有幫助,請考慮支持它的開發:

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
