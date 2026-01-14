package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// UserAgents 用户代理列表（用于轮换）
var UserAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
}

// GetRandomUserAgent 获取随机 User-Agent
func GetRandomUserAgent() string {
	rand.Seed(time.Now().UnixNano())
	return UserAgents[rand.Intn(len(UserAgents))]
}

// SanitizeFilename 清理文件名，移除非法字符
func SanitizeFilename(filename string) string {
	// 移除或替换非法字符
	reg := regexp.MustCompile(`[<>:"/\\|?*]`)
	filename = reg.ReplaceAllString(filename, "_")

	// 限制文件名长度
	if len(filename) > 200 {
		filename = filename[:200]
	}

	return strings.TrimSpace(filename)
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// GetFileSize 获取文件大小
func GetFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// FormatBytes 格式化字节大小
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// MD5Hash 计算字符串的 MD5 哈希
func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// EnsureDir 确保目录存在
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// GetFilePath 获取完整文件路径
func GetFilePath(baseDir, courseName, chapterName, videoName string) string {
	// 清理文件名
	courseName = SanitizeFilename(courseName)
	chapterName = SanitizeFilename(chapterName)
	videoName = SanitizeFilename(videoName)

	// 构建路径
	dir := filepath.Join(baseDir, courseName, chapterName)
	EnsureDir(dir)

	return filepath.Join(dir, videoName)
}

// RetryWithBackoff 带退避的重试机制
func RetryWithBackoff(maxRetries int, initialDelay time.Duration, fn func() error) error {
	var err error
	delay := initialDelay

	for i := 0; i < maxRetries; i++ {
		err = fn()
		if err == nil {
			return nil
		}

		if i < maxRetries-1 {
			time.Sleep(delay)
			delay *= 2 // 指数退避
		}
	}

	return fmt.Errorf("重试 %d 次后仍然失败: %w", maxRetries, err)
}

// RandomDelay 随机延迟（避免请求过于规律）
func RandomDelay(minSeconds, maxSeconds int) {
	rand.Seed(time.Now().UnixNano())
	delay := minSeconds + rand.Intn(maxSeconds-minSeconds+1)
	time.Sleep(time.Duration(delay) * time.Second)
}
