package main

import (
	"flag"
	"fmt"
	"os"

	"tmooc-crawler/internal/config"
	"tmooc-crawler/internal/crawler"
	"tmooc-crawler/pkg/logger"

	"go.uber.org/zap"
)

var (
	configPath = flag.String("config", "./config/config.yaml", "配置文件路径")
	email      = flag.String("email", "", "登录邮箱（可选，优先使用配置文件）")
	password   = flag.String("password", "", "登录密码（可选，优先使用配置文件）")
	courseID   = flag.String("course-id", "", "课程 ID（可选，不指定则下载所有）")
	chapterID  = flag.String("chapter-id", "", "章节 ID（可选，不指定则下载整个课程）")
	output     = flag.String("output", "", "输出目录（可选，默认使用配置文件）")
	concurrent = flag.Int("concurrent", 0, "并发数（可选，默认使用配置文件）")
)

func main() {
	// 解析命令行参数
	flag.Parse()

	// 打印欢迎信息
	printBanner()

	// 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Printf("❌ 加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.InitLogger(cfg.Log.Path, cfg.Log.Level); err != nil {
		fmt.Printf("❌ 初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("TMOOC 视频爬虫启动")

	// 命令行参数覆盖配置文件
	if *email != "" {
		cfg.Account.Email = *email
	}
	if *password != "" {
		cfg.Account.Password = *password
	}
	if *output != "" {
		cfg.Download.Path = *output
	}
	if *concurrent > 0 {
		cfg.Crawler.Concurrent = *concurrent
	}

	// 验证必要参数
	if cfg.Account.Email == "" || cfg.Account.Password == "" {
		logger.Fatal("邮箱和密码不能为空")
	}

	// 创建爬虫实例
	c := crawler.NewCrawler(
		cfg.Account.Email,
		cfg.Account.Password,
		cfg.Download.Path,
		cfg.Crawler.Concurrent,
		cfg.Download.ChunkSize,
		cfg.Crawler.Retry,
		cfg.Crawler.Delay,
		cfg.Crawler.UseBrowser,
	)

	// 启动爬虫
	logger.Info("开始执行爬取任务",
		zap.String("email", cfg.Account.Email),
		zap.String("downloadPath", cfg.Download.Path),
		zap.Int("concurrent", cfg.Crawler.Concurrent),
	)

	if err := c.Start(); err != nil {
		logger.Fatal("爬虫执行失败", zap.Error(err))
	}

	logger.Info("✅ 所有任务完成！")
	fmt.Println("\n✅ 所有任务完成！视频已保存到:", cfg.Download.Path)
}

// printBanner 打印欢迎横幅
func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║        TMOOC 视频爬虫 v1.0                                ║
║        达内慕课网视频批量下载工具                          ║
║                                                           ║
║        作者: AI Assistant                                 ║
║        语言: Go 1.21+                                     ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}
