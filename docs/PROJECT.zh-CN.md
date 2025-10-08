[English](PROJECT.md) | [繁體中文](PROJECT.zh-TW.md) | [简体中文](PROJECT.zh-CN.md)

# Windows 事件日志 API - 完整的 Go 模块

## 项目结构

```
wineventlog/
├── go.mod                      # Go 模块定义
├── LICENSE                     # MIT 许可证
├── README.md                   # 完整文档
├── QUICKSTART.md              # 快速入门指南
├── .gitignore                 # Git 忽略文件
│
├── syscall_windows.go         # 底层 Windows API 绑定
├── event.go                   # 事件结构与解析
├── subscriber.go              # 实时事件订阅
├── query.go                   # 事件查询与过滤
├── channel.go                 # 通道管理操作
├── stub_nowindows.go          # 非 Windows 平台桩代码
├── wineventlog_test.go        # 单元测试
│
└── examples/
    └── main.go                # 完整使用示例
```

## 模块信息

**模块路径：** `github.com/Ricemug/wineventlog`

**Go 版本：** 1.21+

**依赖包：**
- `golang.org/x/sys/windows` - Windows 系统调用

## 安装

```bash
go get github.com/Ricemug/wineventlog
```

## 文件说明

### 核心文件

#### `syscall_windows.go`
底层 syscall 绑定到 wevtapi.dll。实现：
- `EvtSubscribe` - 订阅事件
- `EvtQuery` - 查询事件
- `EvtRender` - 将事件渲染为 XML/值
- `EvtNext` - 获取下一个事件
- `EvtSeek` - 在结果集中搜索
- `EvtClose` - 关闭句柄
- `EvtOpenChannelEnum` - 枚举通道
- 以及更多...

#### `event.go`
事件结构与解析。提供：
- 包含所有事件属性的 `Event` 结构
- `RenderEventAsXML()` - 将事件渲染为 XML
- `RenderEventAsValues()` - 提取事件属性
- `NewEventFromHandle()` - 从句柄创建事件
- `GetEventData()` - 将事件数据提取为 map

#### `subscriber.go`
实时事件订阅。功能：
- `Subscriber` - 事件订阅管理器
- 基于拉取的订阅（无回调）
- 基于 Goroutine 的事件处理
- 优雅的启动/停止
- 自动事件批处理

#### `query.go`
事件查询与过滤。包括：
- `Query` - 查询管理器
- `QueryBuilder` - 流畅的查询构建器
- `Next()` / `GetEvents()` - 检索事件
- `Seek()` - 位置导航
- XPath 查询构建

#### `channel.go`
通道操作。提供：
- `ListChannels()` - 列出所有通道
- `ClearChannel()` - 清除通道（可选备份）
- `ExportChannel()` - 将事件导出到文件
- `GetChannelInfo()` - 获取通道信息
- `Bookmark` - 位置书签
- `ChannelReader` - 简化的读取接口
- `ReadAllEvents()` - 便利函数
- `CountEvents()` - 计算匹配的事件

#### `stub_nowindows.go`
非 Windows 平台的桩代码。允许在 Linux/Mac 上编译，但会返回错误。

### 文档

#### `README.md`
完整的 API 文档，包括：
- 功能概览
- 安装说明
- 所有类型的 API 参考
- 常见通道和事件 ID
- XPath 查询示例
- 错误处理指南
- 性能技巧
- 跨平台注意事项

#### `QUICKSTART.md`
5 分钟快速入门指南，包含：
- 简单的复制粘贴示例
- 常见使用案例
- 最佳实践
- 常见陷阱

### 测试

#### `wineventlog_test.go`
全面的测试，包括：
- 通道列表
- 事件读取
- 查询构建
- 过滤
- 书签
- 搜索
- 性能基准测试

### 示例

#### `examples/main.go`
完整的可执行示例：
1. 列出通道
2. 读取事件
3. 订阅实时事件
4. 使用过滤器查询
5. 导出事件
6. 使用书签
7. 计算事件数量
8. 使用自定义查询订阅

## 在您的项目中使用

### 选项 1：作为外部模块使用

1. 安装模块：
```bash
go get github.com/Ricemug/wineventlog
```

2. 在您的代码中导入：
```go
import "github.com/Ricemug/wineventlog"
```

### 选项 2：将代码供应到项目中

1. 将整个目录复制到您的项目中：
```
your-project/
├── internal/
│   └── wineventlog/
│       ├── syscall_windows.go
│       ├── event.go
│       ├── subscriber.go
│       ├── query.go
│       ├── channel.go
│       └── stub_nowindows.go
```

2. 更新包名称：
```go
package wineventlog  →  package wineventlog
// 或
package wineventlog  →  package yourpackage
```

3. 在您的代码中导入：
```go
import "your-project/internal/wineventlog"
```

### 选项 3：复制特定文件

如果您只需要特定功能：

**基本读取功能：**
- `syscall_windows.go` (必需)
- `event.go` (必需)
- `query.go`
- `channel.go`

**实时监控功能：**
- `syscall_windows.go` (必需)
- `event.go` (必需)
- `subscriber.go`

## 与原始项目集成

要与您的 `aegic/soc` 项目集成：

1. **将模块复制到您的项目：**
```bash
cp -r /path/to/wineventlog /path/to/aegic-soc-go/internal/
```

2. **更新您的 `parser_windows.go`：**
```go
//go:build windows

package winlog

import (
    "aegic/soc/internal/wineventlog"
)

type Parser struct {
    // ... your fields
}

func (p *Parser) Parse(eventHandle wineventlog.EVT_HANDLE) (string, error) {
    return wineventlog.RenderEventAsXML(eventHandle)
}
```

3. **更新您的 `subscriber_windows.go`：**
```go
//go:build windows

package winlog

import (
    "aegic/soc/internal/wineventlog"
)

type Subscriber struct {
    sub *wineventlog.Subscriber
}

func NewSubscriber(channel, query string) *Subscriber {
    sub := wineventlog.NewSubscriber(channel,
        func(event *wineventlog.Event) error {
            // Your event handling logic
            return nil
        },
        wineventlog.WithQuery(query),
    )

    return &Subscriber{sub: sub}
}

func (s *Subscriber) Start() error {
    return s.sub.Start()
}

func (s *Subscriber) Stop() error {
    return s.sub.Stop()
}
```

## API 设计理念

1. **明确的资源管理** - 用户必须对资源调用 `Close()`
2. **无隐藏全局变量** - 所有状态都在结构中
3. **错误优先返回** - 遵循 Go 惯例
4. **跨平台感知** - 在任何地方编译，在 Windows 上执行
5. **功能齐全** - 提供高级和底层 API
6. **零外部依赖** - 仅使用 Go 标准库和 x/sys

## 性能特性

- **事件读取：** 约 1000 事件/秒（单线程）
- **批量读取：** 约 10,000 事件/秒（批量大小 100）
- **订阅：** 实时，延迟 <100ms
- **内存：** 每个事件对象约 1KB（关闭事件以释放）

## 安全考虑

1. **管理员权限** - 访问 Security 日志需要
2. **输入验证** - XPath 查询未经清理
3. **资源限制** - 对事件数量没有内置限制
4. **错误暴露** - Windows 错误可能包含敏感路径

## 已知限制

1. **推送订阅** - 未实现（使用基于拉取的）
2. **远程会话** - 未实现（仅限本地）
3. **事件格式化** - 无来自提供者的消息格式化
4. **通道配置** - 无通道配置 API
5. **高级查询** - 复杂的 XPath 可能需要手动构建

## 未来增强功能

可能的新增功能：
- [ ] 远程会话支持
- [ ] 事件消息格式化
- [ ] 通道配置
- [ ] 基于推送的订阅
- [ ] 结构化事件数据解析
- [ ] 事件过滤回调
- [ ] 连接池
- [ ] 速率限制

## 测试

在 Windows 上执行测试：
```bash
# 所有测试
go test ./...

# 详细输出
go test -v ./...

# 包含覆盖率
go test -cover ./...

# 特定测试
go test -run TestListChannels

# 基准测试
go test -bench=.
```

## 贡献

贡献时请：
1. 将 Windows 专用代码维护在 `*_windows.go` 文件中
2. 保持 `stub_nowindows.go` 中的桩代码更新
3. 为新功能添加测试
4. 更新文档
5. 遵循 Go 惯例

## 版本历史

- **v1.0.0** - 初始版本
  - 完整的 Windows 事件日志 API 覆盖
  - 订阅支持
  - 查询与过滤
  - 通道管理
  - 全面的文档

## 支持

如有问题或疑问：
- GitHub Issues：https://github.com/Ricemug/wineventlog/issues
- 文档：请参阅 README.md 和 QUICKSTART.md

## 许可证

MIT 许可证 - 详见 LICENSE 文件

---

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
