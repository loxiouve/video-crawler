# TMOOC 爬虫项目总览

## 项目架构

本项目采用模块化设计，各模块职责清晰，易于维护和扩展。

### 核心模块

```
tmooc-crawler/
├── cmd/                    # 程序入口
│   └── main.go            # 主程序，处理命令行参数和启动流程
│
├── internal/              # 内部核心模块
│   ├── auth/             # 认证模块
│   │   └── login.go      # 登录管理、Cookie 处理
│   ├── crawler/          # 爬虫模块
│   │   ├── crawler.go    # 爬虫主控制器
│   │   └── parser.go     # 页面解析器
│   ├── downloader/       # 下载模块
│   │   └── downloader.go # 视频下载、进度跟踪
│   └── config/           # 配置模块
│       └── config.go     # 配置加载和管理
│
├── pkg/                   # 公共工具包
│   ├── logger/           # 日志模块
│   │   └── logger.go     # 日志初始化和封装
│   └── utils/            # 工具函数
│       └── utils.go      # 通用工具函数
│
└── config/               # 配置文件
    ├── config.yaml       # 实际配置（不提交到 Git）
    └── config.example.yaml # 配置模板
```

## 技术栈

### 核心依赖

| 库名 | 版本 | 用途 |
|------|------|------|
| chromedp | v0.9.3 | 浏览器自动化，应对 JS 渲染 |
| colly | v2.1.0 | 网页爬取框架 |
| goquery | v1.8.1 | HTML 解析 |
| resty | v2.11.0 | HTTP 客户端 |
| viper | v1.18.2 | 配置管理 |
| zap | v1.26.0 | 高性能日志 |
| cobra | v1.8.0 | 命令行工具 |

### 为什么选择这些技术？

1. **chromedp**：无头浏览器，完美应对 JavaScript 渲染和动态加载
2. **colly**：轻量级爬虫框架，支持并发和请求限流
3. **goquery**：类似 jQuery 的 HTML 解析，简单易用
4. **zap**：Uber 开源的高性能日志库，结构化日志
5. **viper**：强大的配置管理，支持多种格式

## 工作流程

### 1. 启动流程

```
用户启动程序
    ↓
加载配置文件
    ↓
初始化日志系统
    ↓
创建爬虫实例
    ↓
执行登录认证
    ↓
开始爬取任务
```

### 2. 登录流程

```
检查本地 Cookie
    ↓
Cookie 有效？
    ├─ 是 → 直接使用
    └─ 否 → 浏览器自动化登录
              ↓
          获取 Cookie
              ↓
          保存到本地
```

### 3. 爬取流程

```
获取课程列表
    ↓
遍历每个课程
    ↓
获取章节列表
    ↓
遍历每个章节
    ↓
获取视频列表
    ↓
解析真实视频 URL
    ↓
批量下载视频
```

### 4. 下载流程

```
创建下载任务队列
    ↓
启动工作池（并发控制）
    ↓
每个工作线程：
    ├─ 获取任务
    ├─ 检查文件是否存在
    ├─ 下载视频（带重试）
    ├─ 显示进度
    └─ 添加延迟
```

## 反爬机制应对

### 1. User-Agent 轮换

```go
// 随机选择 User-Agent
userAgent := utils.GetRandomUserAgent()
```

### 2. Cookie 管理

```go
// 保持登录状态
cookieStr := loginManager.GetCookieString()
req.Header.Set("Cookie", cookieStr)
```

### 3. 请求延迟

```go
// 随机延迟，避免规律性
utils.RandomDelay(minSeconds, maxSeconds)
```

### 4. 浏览器自动化

```go
// 使用真实浏览器，应对 JS 检测
chromedp.Run(ctx, tasks...)
```

### 5. 请求头伪装

```go
// 完整的请求头
req.Header.Set("Referer", "https://www.tmooc.cn/")
req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
```

### 6. 重试机制

```go
// 指数退避重试
utils.RetryWithBackoff(maxRetries, initialDelay, fn)
```

## 性能优化

### 1. 并发控制

使用工作池模式，限制并发数：

```go
// 创建固定大小的工作池
for i := 0; i < concurrent; i++ {
    go worker(taskChan)
}
```

### 2. 连接复用

HTTP 客户端配置连接池：

```go
Transport: &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
}
```

### 3. 分块下载

大文件分块下载，支持断点续传：

```go
chunkSize := 1048576 // 1MB
```

### 4. 内存优化

使用流式处理，避免一次性加载大文件：

```go
io.Copy(out, resp.Body)
```

## 错误处理

### 1. 分层错误处理

```go
// 底层返回错误
if err != nil {
    return fmt.Errorf("操作失败: %w", err)
}

// 上层记录日志
logger.Error("下载失败", zap.Error(err))
```

### 2. 优雅降级

```go
// Cookie 失效时重新登录
if !ValidateCookies() {
    Login()
}
```

### 3. 详细日志

```go
// 结构化日志，便于排查问题
logger.Info("下载进度",
    zap.String("file", filename),
    zap.Float64("percentage", percentage),
)
```

## 扩展性设计

### 1. 接口抽象

```go
// 解析器接口
type Parser interface {
    ParseCourseList(html string) ([]*Course, error)
    ParseVideoURL(html string) (string, error)
}
```

### 2. 策略模式

```go
// 支持多种获取方式
if useBrowser {
    html = fetchWithBrowser(url)
} else {
    html = fetchWithHTTP(url)
}
```

### 3. 配置驱动

所有参数都可通过配置文件调整，无需修改代码。

## 安全考虑

### 1. 敏感信息保护

- 配置文件不提交到 Git
- Cookie 本地加密存储（可扩展）

### 2. 输入验证

```go
// 清理文件名，防止路径遍历
filename = SanitizeFilename(filename)
```

### 3. 超时控制

```go
// 防止请求挂起
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
```

## 测试建议

### 1. 单元测试

```bash
# 测试工具函数
go test ./pkg/utils/...

# 测试解析器
go test ./internal/crawler/...
```

### 2. 集成测试

```bash
# 测试完整流程
go test ./cmd/...
```

### 3. 性能测试

```bash
# 压力测试
go test -bench=. ./...
```

## 未来改进方向

### 1. 功能增强

- [ ] 支持视频加密解密
- [ ] 添加 Web 管理界面
- [ ] 支持更多视频网站
- [ ] 视频格式转换
- [ ] 字幕下载

### 2. 性能优化

- [ ] 分布式下载
- [ ] 断点续传优化
- [ ] 智能限速
- [ ] 缓存机制

### 3. 用户体验

- [ ] 图形界面（GUI）
- [ ] 下载队列管理
- [ ] 实时进度显示
- [ ] 邮件通知

### 4. 运维支持

- [ ] Docker 容器化
- [ ] 监控告警
- [ ] 自动更新
- [ ] 日志分析

## 贡献指南

欢迎提交 Issue 和 Pull Request！

### 代码规范

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 添加必要的注释
- 编写单元测试

### 提交规范

```
类型(范围): 简短描述

详细描述

相关 Issue: #123
```

类型：
- feat: 新功能
- fix: 修复 bug
- docs: 文档更新
- style: 代码格式
- refactor: 重构
- test: 测试
- chore: 构建/工具

## 许可证

本项目仅供学习交流使用。
