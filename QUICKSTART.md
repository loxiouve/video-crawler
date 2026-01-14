# 快速入门指南

## 5 分钟快速上手

### 第 1 步：检查环境

确保你已安装 Go 1.21+：

```bash
go version
```

### 第 2 步：安装依赖

```bash
go mod tidy
```

### 第 3 步：配置账号

配置文件已经为你准备好了，位于 `config/config.yaml`，里面已经填入了你提供的账号信息：

```yaml
account:
  email: "changlj@tedu.cn"
  password: "Fk28r3cj"
```

### 第 4 步：编译程序

```bash
# 方式一：使用 Makefile
make build

# 方式二：直接编译
go build -o tmooc-crawler cmd/main.go
```

### 第 5 步：运行爬虫

```bash
# 方式一：直接运行编译好的程序
./tmooc-crawler

# 方式二：使用 Go 运行
go run cmd/main.go

# 方式三：使用启动脚本
./start.sh
```

## 运行流程

程序启动后会自动执行以下步骤：

1. ✅ 加载配置文件
2. ✅ 初始化日志系统
3. ✅ 执行登录认证（首次会使用浏览器自动化登录）
4. ✅ 获取课程列表
5. ✅ 遍历每个课程的章节
6. ✅ 下载所有视频到 `downloads/` 目录

## 下载的文件结构

```
downloads/
├── 课程1/
│   ├── 第1章/
│   │   ├── 视频1.mp4
│   │   ├── 视频2.mp4
│   │   └── ...
│   ├── 第2章/
│   │   └── ...
│   └── ...
└── 课程2/
    └── ...
```

## 常用命令

```bash
# 查看帮助
./tmooc-crawler --help

# 下载指定课程
./tmooc-crawler --course-id=12345

# 设置并发数（加快下载速度）
./tmooc-crawler --concurrent=5

# 指定输出目录
./tmooc-crawler --output=./my-videos

# 查看日志
tail -f logs/$(date +%Y-%m-%d).log
```

## 调整配置

如果需要调整爬虫行为，编辑 `config/config.yaml`：

```yaml
crawler:
  concurrent: 3      # 并发数：1-5 推荐
  delay: 2          # 请求延迟：2-5 秒推荐
  use_browser: true # 使用浏览器模式（推荐）
```

## 注意事项

⚠️ **首次运行**：
- 首次运行会使用浏览器自动化登录，需要等待几秒
- 登录成功后会保存 Cookie 到 `cookies.json`
- 后续运行会直接使用保存的 Cookie，无需重新登录

⚠️ **下载速度**：
- 建议并发数设置为 3-5
- 请求延迟建议 2-5 秒
- 避免在高峰时段运行

⚠️ **网络问题**：
- 如果下载失败，程序会自动重试 3 次
- 可以查看日志文件了解详细错误信息

## 故障排查

### 问题 1：登录失败

```bash
# 删除旧的 Cookie，重新登录
rm cookies.json
./tmooc-crawler
```

### 问题 2：找不到 Chrome

```bash
# macOS 安装 Chrome
brew install --cask google-chrome

# 或者禁用浏览器模式
# 编辑 config/config.yaml，设置 use_browser: false
```

### 问题 3：下载失败

```bash
# 查看详细日志
tail -100 logs/$(date +%Y-%m-%d).log

# 降低并发数和增加延迟
# 编辑 config/config.yaml
# concurrent: 2
# delay: 5
```

## 进阶使用

查看完整文档：
- [README.md](README.md) - 项目说明
- [USAGE.md](USAGE.md) - 详细使用指南
- [PROJECT_OVERVIEW.md](PROJECT_OVERVIEW.md) - 项目架构

## 获取帮助

如有问题，请查看：
1. 日志文件：`logs/` 目录
2. 配置文件：`config/config.yaml`
3. 使用文档：`USAGE.md`
