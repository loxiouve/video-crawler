package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"tmooc-crawler/pkg/logger"
	"tmooc-crawler/pkg/utils"

	"go.uber.org/zap"
)

// Downloader 下载器
type Downloader struct {
	Client      *http.Client
	ChunkSize   int
	MaxRetries  int
	CookieStr   string
	Concurrent  int
	downloadDir string
}

// DownloadTask 下载任务
type DownloadTask struct {
	URL      string
	FilePath string
	FileName string
}

// DownloadProgress 下载进度
type DownloadProgress struct {
	Total      int64
	Downloaded int64
	Percentage float64
	Speed      string
}

// NewDownloader 创建下载器
func NewDownloader(downloadDir, cookieStr string, concurrent, chunkSize, maxRetries int) *Downloader {
	return &Downloader{
		Client: &http.Client{
			Timeout: 300 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		ChunkSize:   chunkSize,
		MaxRetries:  maxRetries,
		CookieStr:   cookieStr,
		Concurrent:  concurrent,
		downloadDir: downloadDir,
	}
}

// Download 下载单个文件
func (d *Downloader) Download(url, filePath string) error {
	logger.Info("开始下载", zap.String("url", url), zap.String("path", filePath))

	// 确保目录存在
	dir := filepath.Dir(filePath)
	if err := utils.EnsureDir(dir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 检查文件是否已存在
	if utils.FileExists(filePath) {
		logger.Info("文件已存在，跳过下载", zap.String("path", filePath))
		return nil
	}

	// 使用重试机制下载
	return utils.RetryWithBackoff(d.MaxRetries, 2*time.Second, func() error {
		return d.downloadFile(url, filePath)
	})
}

// downloadFile 执行实际下载
func (d *Downloader) downloadFile(url, filePath string) error {
	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	d.setHeaders(req)

	// 发送请求
	resp, err := d.Client.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP 状态码错误: %d", resp.StatusCode)
	}

	// 创建临时文件
	tempFile := filePath + ".tmp"
	out, err := os.Create(tempFile)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer out.Close()

	// 获取文件大小
	totalSize := resp.ContentLength

	// 下载进度跟踪
	startTime := time.Now()
	var lastReportedPercent int

	// 创建进度读取器
	reader := &progressReader{
		reader: resp.Body,
		total:  totalSize,
		onProgress: func(current int64) {
			elapsed := time.Since(startTime).Seconds()
			speed := float64(current) / elapsed
			percentage := float64(current) / float64(totalSize) * 100
			currentPercent := int(percentage)

			// 每 10% 打印一次，避免重复打印
			if currentPercent%10 == 0 && currentPercent != lastReportedPercent {
				logger.Info("下载进度",
					zap.String("file", filepath.Base(filePath)),
					zap.String("downloaded", utils.FormatBytes(current)),
					zap.String("total", utils.FormatBytes(totalSize)),
					zap.Float64("percentage", percentage),
					zap.String("speed", utils.FormatBytes(int64(speed))+"/s"),
				)
				lastReportedPercent = currentPercent
			}
		},
	}

	// 复制数据
	_, err = io.Copy(out, reader)
	if err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("下载失败: %w", err)
	}

	// 重命名临时文件
	if err := os.Rename(tempFile, filePath); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("重命名文件失败: %w", err)
	}

	logger.Info("下载完成",
		zap.String("file", filepath.Base(filePath)),
		zap.String("size", utils.FormatBytes(totalSize)),
		zap.Duration("duration", time.Since(startTime)),
	)

	return nil
}

// DownloadBatch 批量下载
func (d *Downloader) DownloadBatch(tasks []*DownloadTask) error {
	logger.Info("开始批量下载", zap.Int("total", len(tasks)))

	// 创建任务通道
	taskChan := make(chan *DownloadTask, len(tasks))
	errChan := make(chan error, len(tasks))

	// 添加任务到通道
	for _, task := range tasks {
		taskChan <- task
	}
	close(taskChan)

	// 创建工作池
	var wg sync.WaitGroup
	for i := 0; i < d.Concurrent; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range taskChan {
				logger.Info("工作线程处理任务",
					zap.Int("worker", workerID),
					zap.String("file", task.FileName),
				)

				if err := d.Download(task.URL, task.FilePath); err != nil {
					logger.Error("下载失败",
						zap.String("file", task.FileName),
						zap.Error(err),
					)
					errChan <- err
				}

				// 添加延迟，避免请求过快
				utils.RandomDelay(1, 3)
			}
		}(i)
	}

	// 等待所有任务完成
	wg.Wait()
	close(errChan)

	// 收集错误
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		logger.Warn("部分文件下载失败", zap.Int("failed", len(errors)))
		return fmt.Errorf("有 %d 个文件下载失败", len(errors))
	}

	logger.Info("批量下载完成", zap.Int("total", len(tasks)))
	return nil
}

// setHeaders 设置请求头
func (d *Downloader) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", utils.GetRandomUserAgent())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Referer", "https://www.tmooc.cn/")
	req.Header.Set("Origin", "https://www.tmooc.cn")

	if d.CookieStr != "" {
		req.Header.Set("Cookie", d.CookieStr)
	}
}

// progressReader 进度读取器
type progressReader struct {
	reader     io.Reader
	total      int64
	current    int64
	onProgress func(int64)
	lastReport int64
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	pr.current += int64(n)

	// 每下载 1MB 报告一次进度
	if pr.onProgress != nil && pr.current-pr.lastReport >= 1024*1024 {
		pr.onProgress(pr.current)
		pr.lastReport = pr.current
	}

	return n, err
}
