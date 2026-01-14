package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"tmooc-crawler/pkg/logger"
	"tmooc-crawler/pkg/utils"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

// CookieStore Cookie 存储文件
const CookieStore = "./cookies.json"

// LoginManager 登录管理器
type LoginManager struct {
	Email    string
	Password string
	Cookies  []*Cookie
}

// Cookie 结构
type Cookie struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Expires  float64 `json:"expires"`
	HTTPOnly bool    `json:"httpOnly"`
	Secure   bool    `json:"secure"`
}

// NewLoginManager 创建登录管理器
func NewLoginManager(email, password string) *LoginManager {
	return &LoginManager{
		Email:    email,
		Password: password,
	}
}

// Login 执行登录操作
func (lm *LoginManager) Login() error {
	logger.Info("开始登录流程", zap.String("email", lm.Email))

	// 尝试加载已保存的 Cookie
	if lm.LoadCookies() {
		logger.Info("成功加载已保存的 Cookie")
		if lm.ValidateCookies() {
			logger.Info("Cookie 验证成功，跳过登录")
			return nil
		}
		logger.Warn("Cookie 已过期，需要重新登录")
	}

	// 使用浏览器自动化登录
	if err := lm.LoginWithBrowser(); err != nil {
		return fmt.Errorf("浏览器登录失败: %w", err)
	}

	// 保存 Cookie
	if err := lm.SaveCookies(); err != nil {
		logger.Warn("保存 Cookie 失败", zap.Error(err))
	}

	logger.Info("登录成功")
	return nil
}

// LoginWithBrowser 使用浏览器自动化登录
func (lm *LoginManager) LoginWithBrowser() error {
	logger.Info("使用浏览器自动化登录")

	// 创建浏览器上下文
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

	// 设置超时
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var cookies []*Cookie

	// 执行登录流程
	err := chromedp.Run(ctx,
		// 访问登录页面
		chromedp.Navigate("https://www.tmooc.cn/"),
		chromedp.Sleep(2*time.Second),

		// 等待页面加载
		chromedp.WaitVisible(`body`, chromedp.ByQuery),

		// 查找并点击登录按钮（需要根据实际页面调整选择器）
		chromedp.Click(`a[href*="login"], button:contains("登录"), .login-btn`, chromedp.ByQuery),
		chromedp.Sleep(1*time.Second),

		// 输入邮箱
		chromedp.WaitVisible(`input[type="email"], input[name="email"], input[placeholder*="邮箱"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[type="email"], input[name="email"], input[placeholder*="邮箱"]`, lm.Email, chromedp.ByQuery),

		// 输入密码
		chromedp.SendKeys(`input[type="password"], input[name="password"]`, lm.Password, chromedp.ByQuery),

		// 点击登录按钮
		chromedp.Click(`button[type="submit"], button:contains("登录"), .submit-btn`, chromedp.ByQuery),

		// 等待登录完成（等待页面跳转或特定元素出现）
		chromedp.Sleep(5*time.Second),

		// 获取 Cookies
		chromedp.ActionFunc(func(ctx context.Context) error {
			cookiesData, err := network.GetCookies().Do(ctx)
			if err != nil {
				return err
			}

			for _, c := range cookiesData {
				cookies = append(cookies, &Cookie{
					Name:     c.Name,
					Value:    c.Value,
					Domain:   c.Domain,
					Path:     c.Path,
					Expires:  float64(c.Expires),
					HTTPOnly: c.HTTPOnly,
					Secure:   c.Secure,
				})
			}
			return nil
		}),
	)

	if err != nil {
		return fmt.Errorf("浏览器操作失败: %w", err)
	}

	if len(cookies) == 0 {
		return fmt.Errorf("未获取到 Cookie，登录可能失败")
	}

	lm.Cookies = cookies
	logger.Info("成功获取 Cookie", zap.Int("count", len(cookies)))

	return nil
}

// SaveCookies 保存 Cookie 到文件
func (lm *LoginManager) SaveCookies() error {
	data, err := json.MarshalIndent(lm.Cookies, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(CookieStore, data, 0644)
}

// LoadCookies 从文件加载 Cookie
func (lm *LoginManager) LoadCookies() bool {
	if !utils.FileExists(CookieStore) {
		return false
	}

	data, err := os.ReadFile(CookieStore)
	if err != nil {
		return false
	}

	var cookies []*Cookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return false
	}

	lm.Cookies = cookies
	return len(cookies) > 0
}

// ValidateCookies 验证 Cookie 是否有效
func (lm *LoginManager) ValidateCookies() bool {
	if len(lm.Cookies) == 0 {
		return false
	}

	// 检查 Cookie 是否过期
	now := float64(time.Now().Unix())
	for _, cookie := range lm.Cookies {
		if cookie.Expires > 0 && cookie.Expires < now {
			return false
		}
	}

	return true
}

// GetCookieString 获取 Cookie 字符串
func (lm *LoginManager) GetCookieString() string {
	var cookieStr string
	for i, cookie := range lm.Cookies {
		if i > 0 {
			cookieStr += "; "
		}
		cookieStr += fmt.Sprintf("%s=%s", cookie.Name, cookie.Value)
	}
	return cookieStr
}
