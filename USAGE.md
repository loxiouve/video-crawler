# TMOOC 爬虫使用指南

## 快速开始

### 1. 环境准备

确保你的系统已安装：
- Go 1.21 或更高版本
- Chrome 或 Chromium 浏览器（用于浏览器自动化）

### 2. 安装依赖

```bash
# 方式一：使用 Makefile
make install

# 方式二：手动安装
go mod download
go mod tidy
```

### 3. 配置文件

复制配置文件模板并填入你的信息：

```bash
cp config/config.example.yaml config/config.yaml
```

编辑 `config/config.yaml`，填入你的账号信息：

```yaml
account:
  email: "changlj@tedu.cn"
  password: "Fk28r3cj"
```

### 4. 运行爬虫

```bash
# 方式一：使用 Makefile
make run

# 方式二：直接运行
go run cmd/main.go

# 方式三：编译后运行
make build
./tmooc-crawler
```

## 高级用法

### 命令行参数

```bash
# 指定配置文件
./tmooc-crawler --config=/path/to/config.yaml

# 覆盖配置文件中的账号信息
./tmooc-crawler --email=your@email.com --password=yourpassword

# 指定输出目录
./tmooc-crawler --output=./my-videos

# 设置并发数
./tmooc-crawler --concurrent=5

# 下载指定课程
./tmooc-crawler --course-id=12345

# 下载指定章节
./tmooc-crawler --course-id=12345 --chapter-id=67890
```

### 配置说明

#### 爬虫配置

- `concurrent`: 并发下载数，建议 1-5，过大可能被限流
- `delay`: 请求延迟（秒），建议 2-5，避免请求过快
- `timeout`: 请求超时时间（秒）
- `retry`: 失败重试次数
- `use_browser`: 是否使用浏览器模式，应对 JavaScript 渲染

#### 下载配置

- `path`: 下载保存路径
- `chunk_size`: 分块下载大小（字节）
- `resume`: 是否支持断点续传

#### 日志配置

- `level`: 日志级别
  - `debug`: 调试信息（最详细）
  - `info`: 一般信息
  - `warn`: 警告信息
  - `error`: 错误信息
- `path`: 日志保存路径

#### 代理配置（可选）

如果需要使用代理：

```yaml
proxy:
  enabled: true
  url: "http://127.0.0.1:7890"
```

## 目录结构

下载的视频会按以下结构组织：

```
downloads/
├── 课程名称1/
│   ├── 章节1/
│   │   ├── 视频1.mp4
│   │   ├── 视频2.mp4
│   │   └── ...
│   ├── 章节2/
│   │   └── ...
│   └── ...
├── 课程名称2/
│   └── ...
└── ...
```

## 常见问题

### 1. 登录失败

**问题**：提示登录失败或 Cookie 无效

**解决方案**：
- 检查账号密码是否正确
- 删除 `cookies.json` 文件，重新登录
- 确保网络连接正常
- 检查网站是否更新了登录方式

### 2. 下载失败

**问题**：视频下载失败或中断

**解决方案**：
- 检查网络连接
- 降低并发数（`concurrent`）
- 增加请求延迟（`delay`）
- 查看日志文件了解详细错误信息

### 3. 找不到视频 URL

**问题**：无法解析视频真实地址

**解决方案**：
- 启用浏览器模式（`use_browser: true`）
- 网站可能更新了页面结构，需要更新解析器
- 查看日志中的 HTML 内容，手动分析页面结构

### 4. 被限流或封禁

**问题**：请求被拒绝或 IP 被封

**解决方案**：
- 降低并发数
- 增加请求延迟
- 使用代理服务器
- 在非高峰时段运行

### 5. Chrome 浏览器问题

**问题**：提示找不到 Chrome 或浏览器启动失败

**解决方案**：
- 确保已安装 Chrome 或 Chromium
- macOS: `brew install --cask google-chrome`
- Linux: `sudo apt install chromium-browser`
- 或禁用浏览器模式（`use_browser: false`）

## 性能优化建议

1. **合理设置并发数**：根据网络带宽和服务器响应，建议 3-5
2. **适当延迟请求**：避免触发反爬机制，建议 2-5 秒
3. **非高峰时段运行**：晚上或凌晨下载成功率更高
4. **使用有线网络**：比 WiFi 更稳定
5. **定期清理日志**：避免日志文件过大

## 注意事项

⚠️ **重要提醒**：

1. 本工具仅供授权用户使用
2. 请遵守网站服务条款和版权规定
3. 下载内容仅供个人学习使用
4. 请勿传播或商用下载的视频
5. 合理控制下载频率，避免对服务器造成压力

## 日志查看

日志文件保存在 `logs/` 目录下，按日期命名：

```bash
# 查看今天的日志
cat logs/2026-01-14.log

# 实时查看日志
tail -f logs/2026-01-14.log

# 搜索错误日志
grep "ERROR" logs/*.log
```

## 清理数据

```bash
# 清理所有下载和日志
make clean

# 手动清理
rm -rf downloads/*
rm -rf logs/*
rm -f cookies.json
```

## 更新项目

```bash
# 拉取最新代码
git pull

# 重新安装依赖
make install

# 重新编译
make build
```

## 技术支持

如遇到问题：

1. 查看日志文件了解详细错误
2. 检查配置文件是否正确
3. 参考本文档的常见问题部分
4. 提交 Issue 并附上日志信息
