# TMOOC 视频爬虫项目

## 项目简介

这是一个基于 Go 语言开发的达内慕课网（tmooc.cn）视频爬虫工具，用于批量下载授权的视频课程内容。

## 功能特性

- ✅ 用户登录认证（支持 Cookie 持久化）
- ✅ 课程列表获取
- ✅ 视频信息解析
- ✅ 多线程并发下载
- ✅ 断点续传支持
- ✅ 反爬虫机制应对（User-Agent 轮换、请求延迟、Cookie 管理）
- ✅ 下载进度显示
- ✅ 日志记录
- ✅ 配置文件管理

## 项目结构

```
tmooc-crawler/
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── auth/
│   │   └── login.go         # 登录认证模块
│   ├── crawler/
│   │   ├── crawler.go       # 爬虫核心逻辑
│   │   └── parser.go        # 页面解析模块
│   ├── downloader/
│   │   └── downloader.go    # 视频下载模块
│   └── config/
│       └── config.go        # 配置管理
├── pkg/
│   ├── logger/
│   │   └── logger.go        # 日志工具
│   └── utils/
│       └── utils.go         # 通用工具函数
├── config/
│   └── config.yaml          # 配置文件
├── downloads/               # 下载目录
├── logs/                    # 日志目录
├── go.mod                   # Go 模块文件
├── go.sum                   # 依赖校验文件
└── README.md               # 项目说明文档
```

## 技术栈

- **Go 1.21+**：主要编程语言
- **chromedp**：浏览器自动化（应对 JavaScript 渲染）
- **colly**：网页爬取框架
- **goquery**：HTML 解析
- **viper**：配置管理
- **zap**：高性能日志库
- **go-resty**：HTTP 客户端

## 安装依赖

```bash
go mod init tmooc-crawler
go mod tidy
```

## 配置说明

编辑 `config/config.yaml` 文件：

```yaml
# 登录信息
account:
  email: "your_email@example.com"
  password: "your_password"

# 爬虫配置
crawler:
  concurrent: 3              # 并发下载数
  delay: 2                   # 请求延迟（秒）
  timeout: 30                # 请求超时（秒）
  retry: 3                   # 重试次数
  
# 下载配置
download:
  path: "./downloads"        # 下载路径
  chunk_size: 1048576       # 分块大小（1MB）
  
# 日志配置
log:
  level: "info"             # 日志级别：debug/info/warn/error
  path: "./logs"            # 日志路径
```

## 使用方法

### 1. 基本使用

```bash
# 下载所有课程
go run cmd/main.go

# 下载指定课程
go run cmd/main.go --course-id 12345

# 下载指定章节
go run cmd/main.go --course-id 12345 --chapter-id 67890
```

### 2. 命令行参数

- `--email`：登录邮箱（可选，优先使用配置文件）
- `--password`：登录密码（可选，优先使用配置文件）
- `--course-id`：课程 ID（可选，不指定则下载所有）
- `--chapter-id`：章节 ID（可选，不指定则下载整个课程）
- `--output`：输出目录（可选，默认使用配置文件）
- `--concurrent`：并发数（可选，默认 3）

### 3. 编译运行

```bash
# 编译
go build -o tmooc-crawler cmd/main.go

# 运行
./tmooc-crawler
```

## 反爬机制应对策略

1. **User-Agent 轮换**：模拟真实浏览器请求
2. **Cookie 管理**：保持登录状态，避免频繁登录
3. **请求延迟**：控制请求频率，避免触发限流
4. **浏览器自动化**：使用 chromedp 应对 JavaScript 渲染和动态加载
5. **请求头伪装**：添加 Referer、Accept 等完整请求头
6. **IP 代理池**：（可选）支持代理配置
7. **重试机制**：失败自动重试，提高成功率

## 注意事项

1. 本工具仅供授权用户使用，请遵守网站服务条款
2. 请合理控制并发数和请求频率，避免对服务器造成压力
3. 下载的视频内容仅供个人学习使用，请勿传播
4. 建议在非高峰时段使用，提高下载成功率

## 开发计划

- [x] 基础框架搭建
- [x] 登录认证模块
- [x] 课程列表爬取
- [x] 视频下载功能
- [ ] 视频加密解密（如需要）
- [ ] Web 管理界面
- [ ] Docker 容器化部署
- [ ] 下载队列管理
- [ ] 视频格式转换

## 许可证

本项目仅供学习交流使用，使用者需自行承担法律责任。

## 联系方式

如有问题或建议，请提交 Issue。
