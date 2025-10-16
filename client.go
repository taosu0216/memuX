package memuX

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL 是 MemU API 的默认基础 URL
	DefaultBaseURL = "https://api.memu.so/api/v1"
	// DefaultTimeout 是默认的 HTTP 超时时间
	DefaultTimeout = 30 * time.Second
)

// Client 是 MemU SDK 的主客户端
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Config 用于配置客户端
type Config struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

// NewClient 创建一个新的 MemU 客户端
func NewClient(apiKey string) *Client {
	return NewClientWithConfig(Config{
		APIKey:  apiKey,
		BaseURL: DefaultBaseURL,
		Timeout: DefaultTimeout,
	})
}

// NewClientWithConfig 使用自定义配置创建客户端
func NewClientWithConfig(config Config) *Client {
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.Timeout == 0 {
		config.Timeout = DefaultTimeout
	}

	return &Client{
		apiKey:  config.APIKey,
		baseURL: config.BaseURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// doRequest 执行 HTTP 请求
func (c *Client) doRequest(method, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("序列化请求体失败: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	url := c.baseURL + path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("执行请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIError
		if err := json.Unmarshal(respBody, &apiErr); err != nil {
			return fmt.Errorf("API 请求失败 (状态码: %d): %s", resp.StatusCode, string(respBody))
		}
		apiErr.StatusCode = resp.StatusCode
		return &apiErr
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("解析响应失败: %w", err)
		}
	}

	return nil
}

// APIError 表示 API 错误响应
type APIError struct {
	StatusCode   int    `json:"-"`
	Message      string `json:"message,omitempty"`
	ErrorMessage string `json:"error,omitempty"`
	Details      string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("API 错误 (状态码 %d): %s", e.StatusCode, e.Message)
	}
	if e.ErrorMessage != "" {
		return fmt.Sprintf("API 错误 (状态码 %d): %s", e.StatusCode, e.ErrorMessage)
	}
	return fmt.Sprintf("API 错误 (状态码 %d)", e.StatusCode)
}
