package crawler

import (
	"context"
	"fmt"
	"time"

	"tmooc-crawler/internal/auth"
	"tmooc-crawler/internal/downloader"
	"tmooc-crawler/pkg/logger"
	"tmooc-crawler/pkg/utils"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/gocolly/colly/v2"
	"go.uber.org/zap"
)

// Crawler 爬虫主控制器
type Crawler struct {
	loginManager *auth.LoginManager
	parser       *Parser
	downloader   *downloader.Downloader
	collector    *colly.Collector
	useBrowser   bool
	delay        int
}

// NewCrawler 创建爬虫实例
func NewCrawler(email, password, downloadDir string, concurrent, chunkSize, maxRetries, delay int, useBrowser bool) *Crawler {
	loginManager := auth.NewLoginManager(email, password)
	parser := NewParser()

	// 创建 colly 收集器
	c := colly.NewCollector(
		colly.UserAgent(utils.GetRandomUserAgent()),
		colly.AllowURLRevisit(),
	)

	// 设置请求延迟
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Delay:       time.Duration(delay) * time.Second,
		RandomDelay: 2 * time.Second,
	})

	return &Crawler{
		loginManager: loginManager,
		parser:       parser,
		collector:    c,
		useBrowser:   useBrowser,
		delay:        delay,
	}
}

// Start 启动爬虫
func (c *Crawler) Start() error {
	logger.Info("启动爬虫")

	// 执行登录
	if err := c.loginManager.Login(); err != nil {
		return fmt.Errorf("登录失败: %w", err)
	}

	// 初始化下载器
	c.downloader = downloader.NewDownloader(
		"./downloads",
		c.loginManager.GetCookieString(),
		3,
		1048576,
		3,
	)

	// 获取课程列表
	courses, err := c.GetCourseList()
	if err != nil {
		return fmt.Errorf("获取课程列表失败: %w", err)
	}

	logger.Info("获取到课程列表", zap.Int("count", len(courses)))

	// 遍历课程
	for _, course := range courses {
		logger.Info("处理课程", zap.String("title", course.Title))

		// 获取章节列表
		chapters, err := c.GetChapterList(course.ID)
		if err != nil {
			logger.Error("获取章节列表失败", zap.String("course", course.Title), zap.Error(err))
			continue
		}

		course.Chapters = chapters

		// 遍历章节
		for _, chapter := range chapters {
			logger.Info("处理章节", zap.String("title", chapter.Title))

			// 获取视频列表
			videos, err := c.GetVideoList(course.ID, chapter.ID)
			if err != nil {
				logger.Error("获取视频列表失败", zap.String("chapter", chapter.Title), zap.Error(err))
				continue
			}

			chapter.Videos = videos

			// 下载视频
			if err := c.DownloadVideos(course, chapter); err != nil {
				logger.Error("下载视频失败", zap.String("chapter", chapter.Title), zap.Error(err))
			}

			// 添加延迟
			utils.RandomDelay(c.delay, c.delay+2)
		}
	}

	logger.Info("爬虫任务完成")
	return nil
}

// GetCourseList 获取课程列表
func (c *Crawler) GetCourseList() ([]*Course, error) {
	logger.Info("获取课程列表")

	var html string
	var err error

	if c.useBrowser {
		html, err = c.fetchWithBrowser("https://www.tmooc.cn/course")
	} else {
		html, err = c.fetchWithHTTP("https://www.tmooc.cn/course")
	}

	if err != nil {
		return nil, err
	}

	return c.parser.ParseCourseList(html)
}

// GetChapterList 获取章节列表
func (c *Crawler) GetChapterList(courseID string) ([]*Chapter, error) {
	logger.Info("获取章节列表", zap.String("courseID", courseID))

	url := fmt.Sprintf("https://www.tmooc.cn/course/%s", courseID)

	var html string
	var err error

	if c.useBrowser {
		html, err = c.fetchWithBrowser(url)
	} else {
		html, err = c.fetchWithHTTP(url)
	}

	if err != nil {
		return nil, err
	}

	return c.parser.ParseChapterList(html)
}

// GetVideoList 获取视频列表
func (c *Crawler) GetVideoList(courseID, chapterID string) ([]*Video, error) {
	logger.Info("获取视频列表",
		zap.String("courseID", courseID),
		zap.String("chapterID", chapterID),
	)

	url := fmt.Sprintf("https://www.tmooc.cn/course/%s/chapter/%s", courseID, chapterID)

	var html string
	var err error

	if c.useBrowser {
		html, err = c.fetchWithBrowser(url)
	} else {
		html, err = c.fetchWithHTTP(url)
	}

	if err != nil {
		return nil, err
	}

	return c.parser.ParseVideoList(html)
}

// DownloadVideos 下载视频
func (c *Crawler) DownloadVideos(course *Course, chapter *Chapter) error {
	logger.Info("开始下载视频",
		zap.String("course", course.Title),
		zap.String("chapter", chapter.Title),
		zap.Int("count", len(chapter.Videos)),
	)

	var tasks []*downloader.DownloadTask

	for _, video := range chapter.Videos {
		// 获取真实视频 URL
		videoURL, err := c.GetRealVideoURL(video.URL)
		if err != nil {
			logger.Error("获取视频 URL 失败", zap.String("video", video.Title), zap.Error(err))
			continue
		}

		// 构建文件路径
		filePath := utils.GetFilePath(
			"./downloads",
			course.Title,
			chapter.Title,
			video.Title+".mp4",
		)

		tasks = append(tasks, &downloader.DownloadTask{
			URL:      videoURL,
			FilePath: filePath,
			FileName: video.Title,
		})
	}

	return c.downloader.DownloadBatch(tasks)
}

// GetRealVideoURL 获取真实视频 URL
func (c *Crawler) GetRealVideoURL(pageURL string) (string, error) {
	logger.Debug("获取真实视频 URL", zap.String("pageURL", pageURL))

	var html string
	var err error

	if c.useBrowser {
		html, err = c.fetchWithBrowser(pageURL)
	} else {
		html, err = c.fetchWithHTTP(pageURL)
	}

	if err != nil {
		return "", err
	}

	return c.parser.ParseVideoURL(html)
}

// fetchWithBrowser 使用浏览器获取页面
func (c *Crawler) fetchWithBrowser(url string) (string, error) {
	logger.Debug("使用浏览器获取页面", zap.String("url", url))

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.UserAgent(utils.GetRandomUserAgent()),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 设置 Cookies
	var tasks chromedp.Tasks
	for _, cookie := range c.loginManager.Cookies {
		expr := cdp.TimeSinceEpoch(time.Unix(int64(cookie.Expires), 0))
		tasks = append(tasks, network.SetCookie(cookie.Name, cookie.Value).
			WithDomain(cookie.Domain).
			WithPath(cookie.Path).
			WithHTTPOnly(cookie.HTTPOnly).
			WithSecure(cookie.Secure).
			WithExpires(&expr))
	}

	var html string
	tasks = append(tasks,
		chromedp.Navigate(url),
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("html", &html),
	)

	if err := chromedp.Run(ctx, tasks); err != nil {
		return "", fmt.Errorf("浏览器操作失败: %w", err)
	}

	return html, nil
}

// fetchWithHTTP 使用 HTTP 客户端获取页面
func (c *Crawler) fetchWithHTTP(url string) (string, error) {
	logger.Debug("使用 HTTP 获取页面", zap.String("url", url))

	var html string

	c.collector.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Cookie", c.loginManager.GetCookieString())
		r.Headers.Set("Referer", "https://www.tmooc.cn/")
	})

	c.collector.OnResponse(func(r *colly.Response) {
		html = string(r.Body)
	})

	c.collector.OnError(func(r *colly.Response, err error) {
		logger.Error("HTTP 请求失败", zap.String("url", url), zap.Error(err))
	})

	if err := c.collector.Visit(url); err != nil {
		return "", err
	}

	return html, nil
}
