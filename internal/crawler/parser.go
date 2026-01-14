package crawler

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Course 课程信息
type Course struct {
	ID          string
	Title       string
	Description string
	Chapters    []*Chapter
}

// Chapter 章节信息
type Chapter struct {
	ID     string
	Title  string
	Videos []*Video
}

// Video 视频信息
type Video struct {
	ID       string
	Title    string
	URL      string
	Duration string
	Size     int64
}

// Parser 页面解析器
type Parser struct{}

// NewParser 创建解析器
func NewParser() *Parser {
	return &Parser{}
}

// ParseCourseList 解析课程列表
func (p *Parser) ParseCourseList(html string) ([]*Course, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析 HTML 失败: %w", err)
	}

	var courses []*Course

	// 根据实际页面结构调整选择器
	doc.Find(".course-item, .course-card, [class*='course']").Each(func(i int, s *goquery.Selection) {
		course := &Course{}

		// 提取课程 ID
		if id, exists := s.Attr("data-id"); exists {
			course.ID = id
		} else if href, exists := s.Find("a").Attr("href"); exists {
			course.ID = extractIDFromURL(href)
		}

		// 提取课程标题
		course.Title = strings.TrimSpace(s.Find(".course-title, .title, h3, h4").First().Text())

		// 提取课程描述
		course.Description = strings.TrimSpace(s.Find(".course-desc, .description, p").First().Text())

		if course.ID != "" && course.Title != "" {
			courses = append(courses, course)
		}
	})

	return courses, nil
}

// ParseChapterList 解析章节列表
func (p *Parser) ParseChapterList(html string) ([]*Chapter, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析 HTML 失败: %w", err)
	}

	var chapters []*Chapter

	// 根据实际页面结构调整选择器
	doc.Find(".chapter-item, .chapter, [class*='chapter']").Each(func(i int, s *goquery.Selection) {
		chapter := &Chapter{}

		// 提取章节 ID
		if id, exists := s.Attr("data-id"); exists {
			chapter.ID = id
		}

		// 提取章节标题
		chapter.Title = strings.TrimSpace(s.Find(".chapter-title, .title, h3, h4").First().Text())

		if chapter.ID != "" && chapter.Title != "" {
			chapters = append(chapters, chapter)
		}
	})

	return chapters, nil
}

// ParseVideoList 解析视频列表
func (p *Parser) ParseVideoList(html string) ([]*Video, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析 HTML 失败: %w", err)
	}

	var videos []*Video

	// 根据实际页面结构调整选择器
	doc.Find(".video-item, .video, [class*='video']").Each(func(i int, s *goquery.Selection) {
		video := &Video{}

		// 提取视频 ID
		if id, exists := s.Attr("data-id"); exists {
			video.ID = id
		}

		// 提取视频标题
		video.Title = strings.TrimSpace(s.Find(".video-title, .title").First().Text())

		// 提取视频 URL
		if url, exists := s.Find("a").Attr("href"); exists {
			video.URL = url
		} else if url, exists := s.Attr("data-url"); exists {
			video.URL = url
		}

		// 提取视频时长
		video.Duration = strings.TrimSpace(s.Find(".duration, .time").First().Text())

		if video.ID != "" && video.Title != "" {
			videos = append(videos, video)
		}
	})

	return videos, nil
}

// ParseVideoURL 从页面中解析真实视频 URL
func (p *Parser) ParseVideoURL(html string) (string, error) {
	// 方法1: 从 script 标签中提取
	re := regexp.MustCompile(`["']?(https?://[^"'\s]+\.(?:mp4|m3u8|flv)[^"'\s]*)["']?`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return matches[1], nil
	}

	// 方法2: 从 video 标签中提取
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err == nil {
		if src, exists := doc.Find("video source").Attr("src"); exists {
			return src, nil
		}
		if src, exists := doc.Find("video").Attr("src"); exists {
			return src, nil
		}
	}

	// 方法3: 从 JSON 数据中提取
	jsonRe := regexp.MustCompile(`["']?url["']?\s*:\s*["']([^"']+)["']`)
	jsonMatches := jsonRe.FindStringSubmatch(html)
	if len(jsonMatches) > 1 {
		return jsonMatches[1], nil
	}

	return "", fmt.Errorf("未找到视频 URL")
}

// extractIDFromURL 从 URL 中提取 ID
func extractIDFromURL(url string) string {
	re := regexp.MustCompile(`/(\d+)`)
	matches := re.FindStringSubmatch(url)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
