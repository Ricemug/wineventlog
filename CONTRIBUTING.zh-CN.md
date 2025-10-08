# 贡献指南

[English](CONTRIBUTING.md) | [繁體中文](CONTRIBUTING.zh-TW.md) | [简体中文](CONTRIBUTING.zh-CN.md)

感谢您对 wineventlog 库的贡献兴趣!我们欢迎社区的贡献,并感谢您帮助让这个项目变得更好。

## 目录

- [行为准则](#行为准则)
- [如何贡献](#如何贡献)
- [开发环境设置](#开发环境设置)
- [代码风格指南](#代码风格指南)
- [测试要求](#测试要求)
- [提交 Pull Request 流程](#提交-pull-request-流程)
- [报告错误](#报告错误)
- [功能建议](#功能建议)
- [联系信息](#联系信息)

## 行为准则

本项目遵守行为准则,所有贡献者都应遵守。请在与其他社区成员的所有互动中保持尊重和建设性。

## 如何贡献

您可以通过以下几种方式为本项目做出贡献:

1. **报告错误** - 帮助我们识别和修复问题
2. **建议功能** - 分享新功能的想法
3. **提交 Pull Request** - 贡献代码改进
4. **改善文档** - 帮助让文档更清晰、更全面
5. **编写测试** - 增加测试覆盖率和可靠性
6. **分享反馈** - 让我们知道您如何使用这个库

## 开发环境设置

### 前置要求

- **操作系统**: Windows(完整功能需要)
- **Go 版本**: 1.21 或更高版本
- **Git**: 版本控制
- **管理员权限**: 测试某些功能时需要(例如访问安全日志)

### 设置步骤

1. **Fork 此仓库** 在 GitHub 上

2. **克隆您的 Fork**:
   ```bash
   git clone https://github.com/YOUR_USERNAME/wineventlog.git
   cd wineventlog
   ```

3. **添加 upstream 远程仓库**:
   ```bash
   git remote add upstream https://github.com/Ricemug/wineventlog.git
   ```

4. **安装依赖包**:
   ```bash
   go mod download
   ```

5. **验证设置**:
   ```bash
   go test ./...
   ```

### 构建项目

```bash
# 构建库
go build ./...

# 运行测试
go test ./...

# 运行测试并显示详细输出
go test -v ./...

# 运行测试并显示覆盖率
go test -cover ./...
```

## 代码风格指南

### Go 惯例

本项目遵循标准的 Go 惯例和习惯用法:

1. **使用 `gofmt`** - 所有代码必须使用 `gofmt` 格式化:
   ```bash
   gofmt -w .
   ```

2. **运行 `go vet`** - 检查常见错误:
   ```bash
   go vet ./...
   ```

3. **遵循 Effective Go** - 遵守 [Effective Go](https://golang.org/doc/effective_go) 的指南

### 具体指南

1. **命名惯例**:
   - 使用描述性的变量、函数和类型名称
   - 遵循 Go 命名惯例(例如 `EventID` 而非 `eventId`)
   - 未导出的名称使用驼峰命名法,导出的名称使用帕斯卡命名法

2. **错误处理**:
   - 总是检查并处理错误
   - 返回错误而不是触发 panic
   - 提供有意义的错误消息
   - 示例:
     ```go
     if err != nil {
         return fmt.Errorf("failed to read event: %w", err)
     }
     ```

3. **注释**:
   - 为所有导出的类型、函数和方法添加 godoc 注释
   - 注释以被描述项目的名称开头
   - 示例:
     ```go
     // Event 代表一个 Windows 事件日志事件及其所有属性。
     type Event struct {
         // ...
     }
     ```

4. **资源管理**:
   - 总是正确关闭 Windows 句柄
   - 使用 `defer` 进行清理操作
   - 示例:
     ```go
     func NewQuery(channel string) (*Query, error) {
         // ... 创建查询
         // 确保使用 Close() 清理
         return query, nil
     }
     ```

5. **线程安全**:
   - 记录线程安全特性
   - 必要时使用互斥锁
   - 避免全局可变状态

6. **Windows API 集成**:
   - 使用来自 Windows API 的有意义的常量名称
   - 添加参考官方 Microsoft 文档的注释
   - 将平台特定的代码保留在 `*_windows.go` 文件中

## 测试要求

### 编写测试

1. **测试覆盖率**:
   - 力求新代码的高测试覆盖率
   - 包含正面和负面测试案例
   - 测试边界情况和错误条件

2. **测试结构**:
   - 适当时使用表格驱动测试
   - 保持测试专注和独立
   - 使用描述性的测试名称(例如 `TestEvent_GetEventData_Success`)

3. **测试示例**:
   ```go
   func TestEvent_GetEventData(t *testing.T) {
       // 设置
       event := createTestEvent(t)
       defer event.Close()

       // 执行
       data, err := event.GetEventData()

       // 验证
       if err != nil {
           t.Fatalf("unexpected error: %v", err)
       }
       if len(data) == 0 {
           t.Error("expected non-empty event data")
       }
   }
   ```

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示详细输出
go test -v ./...

# 运行测试并显示覆盖率报告
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 运行特定测试
go test -v -run TestEventName ./...
```

### 管理员权限

某些测试需要管理员权限才能访问特定事件日志(例如安全日志)。运行这些测试时:

```bash
# 以管理员身份运行(PowerShell)
# 右键点击 PowerShell,选择"以管理员身份运行"
go test ./...
```

## 提交 Pull Request 流程

### 提交前

1. **创建功能分支**:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **进行更改**:
   - 编写清晰、专注的提交
   - 遵循代码风格指南
   - 为新功能添加测试
   - 必要时更新文档

3. **测试您的更改**:
   ```bash
   go test ./...
   go vet ./...
   gofmt -w .
   ```

4. **提交您的更改**:
   ```bash
   git add .
   git commit -m "Add: 简短描述更改内容"
   ```

   使用传统的提交消息格式:
   - `Add: ...` 用于新功能
   - `Fix: ...` 用于错误修复
   - `Update: ...` 用于更新现有功能
   - `Docs: ...` 用于文档更改
   - `Test: ...` 用于测试更改

5. **推送到您的 Fork**:
   ```bash
   git push origin feature/your-feature-name
   ```

### 提交 Pull Request

1. **创建 Pull Request** 在 GitHub 上从您的 Fork 到主要仓库

2. **PR 描述** 应包含:
   - 清楚描述进行了哪些更改
   - 更改的动机
   - 任何相关的问题编号(例如"Fixes #123")
   - 执行的测试
   - 重大更改(如果有)

3. **PR 模板**:
   ```markdown
   ## 描述
   更改的简短描述

   ## 动机
   为什么需要这些更改?

   ## 更改内容
   - 具体更改列表

   ## 测试
   - 如何测试?
   - 添加了哪些测试案例?

   ## 重大更改
   - 是否有重大更改?(是/否)
   - 如果有,请描述迁移路径

   ## 相关问题
   Fixes #issue_number
   ```

### 审查流程

1. 维护者将审查您的 PR
2. 处理任何反馈或要求的更改
3. 一旦获得批准,您的 PR 将被合并

### 合并后

1. **更新您的本地仓库**:
   ```bash
   git checkout main
   git pull upstream main
   ```

2. **删除功能分支**(可选):
   ```bash
   git branch -d feature/your-feature-name
   ```

## 报告错误

报告错误时,请包含:

1. **清楚的标题** - 问题的简短描述
2. **环境**:
   - Go 版本(`go version`)
   - Windows 版本
   - 库版本
3. **重现步骤**:
   - 最小化的代码示例
   - 触发错误的确切步骤
4. **预期行为** - 应该发生什么
5. **实际行为** - 实际发生什么
6. **错误消息** - 完整的错误输出
7. **其他背景信息** - 截图、日志等

### 错误报告模板

```markdown
**环境**
- Go 版本:
- Windows 版本:
- 库版本:

**描述**
错误的清楚描述

**重现步骤**
1. 步骤一
2. 步骤二
3. ...

**预期行为**
应该发生什么

**实际行为**
实际发生什么

**错误消息**
```
在此粘贴错误消息
```

**其他背景信息**
任何其他相关信息
```

## 功能建议

我们欢迎功能建议!提出新功能时:

1. **检查现有问题** - 确保尚未被建议
2. **描述功能** - 清楚解释您想要什么
3. **提供使用案例** - 为什么需要此功能?
4. **示例 API** - 用户将如何与此功能交互?
5. **实现想法** - 对如何实现的任何想法?

### 功能请求模板

```markdown
**功能描述**
提议功能的清楚描述

**使用案例**
- 使用案例 1
- 使用案例 2

**提议的 API**
```go
// 如何使用该功能的示例
```

**优点**
为什么此功能有价值

**可能的实现**
实现的想法(如果有)
```

## 联系信息

- **GitHub Issues**: [https://github.com/Ricemug/wineventlog/issues](https://github.com/Ricemug/wineventlog/issues)
- **GitHub Discussions**: 用于问题和一般讨论
- **文档**: [https://pkg.go.dev/github.com/Ricemug/wineventlog](https://pkg.go.dev/github.com/Ricemug/wineventlog)

## 资源

- [Go 文档](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Windows Event Log API](https://docs.microsoft.com/en-us/windows/win32/wes/windows-event-log)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## 许可

通过为本项目做出贡献,您同意您的贡献将依据 MIT 许可进行许可。

---

## 赞助

如果您觉得这个项目有帮助,请考虑支持它的开发:

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
