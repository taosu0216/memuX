# MemuX - Go SDK for MemU

MemuX 是 [MemU](https://memu.so) 的 Go 语言 SDK，用于在 Go 应用中集成 AI 记忆功能。

## 安装

```bash
go get github.com/taosu0216/memuX
```

## 快速开始

### 初始化客户端

```go
import "github.com/taosu0216/memuX"

// 使用默认配置
client := memux.NewClient("your-api-key")

// 或使用自定义配置
client := memux.NewClientWithConfig(memux.Config{
    APIKey:  "your-api-key",
    BaseURL: "https://api.memu.so/api/v1",
    Timeout: 30 * time.Second,
})
```

### 创建记忆

```go
// 方式1: 使用默认值（最简单）
resp, err := client.Memorize(&memux.MemorizeRequest{
    Messages: []memux.Message{
        {
            Role:    "user",
            Content: "我喜欢吃披萨",
        },
        {
            Role:    "assistant",
            Content: "好的，我记住了你喜欢吃披萨。",
        },
    },
    // UserID, UserName, AgentID, AgentName 会自动使用默认值
})

// 方式2: 自定义所有字段
resp, err := client.Memorize(&memux.MemorizeRequest{
    UserID:    "user-123",
    UserName:  "张三",
    AgentID:   "agent-456",
    AgentName: "智能助手",
    SessionID: "session-789",
    Messages: []memux.Message{
        {
            Role:    "user",
            Content: "我喜欢吃披萨",
        },
        {
            Role:    "assistant",
            Content: "好的，我记住了你喜欢吃披萨。",
        },
    },
    Metadata: map[string]interface{}{
        "source": "chat",
    },
})

if err != nil {
    log.Fatal(err)
}

fmt.Printf("任务 ID: %s\n", resp.TaskID)
```

### 检查任务状态

```go
status, err := client.GetMemorizeStatus(taskID)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("状态: %s, 进度: %d%%\n", status.Status, status.Progress)
```

### 检索记忆

#### 检索默认类别

```go
resp, err := client.RetrieveDefaultCategories(&memux.RetrieveDefaultCategoriesRequest{
    UserID:    "user-123",
    AgentID:   "agent-456",
    SessionID: "session-789",
    Limit:     10,
})

if err != nil {
    log.Fatal(err)
}

for _, category := range resp.Categories {
    fmt.Printf("类别: %s\n", category.Category)
    for _, item := range category.Items {
        fmt.Printf("  - %s\n", item.Content)
    }
}
```

#### 检索相关记忆

```go
resp, err := client.RetrieveRelatedMemory(&memux.RetrieveRelatedMemoryRequest{
    UserID:     "user-123",
    AgentID:    "agent-456",
    SessionID:  "session-789",
    Query:      "用户喜欢什么食物？",
    Categories: []string{"preferences", "food"},
    Limit:      5,
})

if err != nil {
    log.Fatal(err)
}

for _, item := range resp.Items {
    fmt.Printf("记忆: %s (相关性: %.2f)\n", item.Content, item.Relevance)
}
```

### 删除记忆

```go
// 删除特定记忆
resp, err := client.DeleteMemory(&memux.DeleteMemoryRequest{
    UserID:    "user-123",
    MemoryIDs: []string{"memory-1", "memory-2"},
})

// 删除某个时间之前的记忆
resp, err := client.DeleteMemory(&memux.DeleteMemoryRequest{
    UserID:     "user-123",
    BeforeTime: time.Now().Add(-30*24*time.Hour).Unix(), // 30天前
})

// 删除特定类别的记忆
resp, err := client.DeleteMemory(&memux.DeleteMemoryRequest{
    UserID:     "user-123",
    Categories: []string{"preferences"},
})

if err != nil {
    log.Fatal(err)
}

fmt.Printf("已删除 %d 条记忆\n", resp.DeletedCount)
```

## API 参考

### 记忆管理

- `Memorize(*MemorizeRequest) (*MemorizeResponse, error)` - 创建记忆任务
- `GetMemorizeStatus(taskID string) (*TaskStatusResponse, error)` - 获取任务状态
- `DeleteMemory(*DeleteMemoryRequest) (*DeleteMemoryResponse, error)` - 删除记忆

### 记忆检索

- `RetrieveDefaultCategories(*RetrieveDefaultCategoriesRequest) (*RetrieveDefaultCategoriesResponse, error)` - 检索默认类别
- `RetrieveRelatedMemory(*RetrieveRelatedMemoryRequest) (*RetrieveRelatedMemoryResponse, error)` - 检索相关记忆

## 默认值

SDK 提供了以下默认值，如果不传入相应字段，会自动使用：

- `UserID`: `"user001"` - 默认用户 ID
- `UserName`: `"Default User"` - 默认用户名称
- `AgentID`: `"agent001"` - 默认代理 ID
- `AgentName`: `"Default Agent"` - 默认代理名称

这使得单用户场景下的使用更加简便。

## 数据结构

### MemorizeRequest

```go
type MemorizeRequest struct {
    UserID           string                 // 用户 ID（为空时使用默认值 "user001"）
    UserName         string                 // 用户名称（为空时使用默认值 "Default User"）
    AgentID          string                 // 代理 ID（为空时使用默认值 "agent001"）
    AgentName        string                 // 代理名称（为空时使用默认值 "Default Agent"）
    SessionID        string                 // 可选：会话 ID
    ConversationText string                 // 可选：对话文本（纯文本格式）
    Conversation     []Message              // 可选：对话消息数组
    Messages         []Message              // 便捷字段：会自动转换为 Conversation
    Metadata         map[string]interface{} // 可选：元数据
    AutoSummary      *bool                  // 可选：是否自动总结
}
```

**注意**：`Messages`、`Conversation` 和 `ConversationText` 三选一提供即可：
- `Messages` - 最方便，SDK 会自动转换为 `Conversation` 发送给 API
- `Conversation` - 直接发送消息数组给 API
- `ConversationText` - 提供纯文本格式的对话

### Message

```go
type Message struct {
    Role      string                 // 消息角色 (user/assistant/system)
    Content   string                 // 消息内容
    Metadata  map[string]interface{} // 可选：元数据
    Timestamp int64                  // 可选：时间戳
}
```

### MemoryItem

```go
type MemoryItem struct {
    ID          string                 // 记忆 ID
    Content     string                 // 记忆内容
    Category    string                 // 类别
    MemoryType  MemoryType             // 记忆类型 (user/agent)
    Importance  float64                // 重要性分数
    Relevance   float64                // 相关性分数
    Timestamp   int64                  // 时间戳
    SessionID   string                 // 会话 ID
    Metadata    map[string]interface{} // 元数据
}
```

## 错误处理

SDK 提供了结构化的错误处理：

```go
resp, err := client.Memorize(req)
if err != nil {
    // 检查是否是 API 错误
    if apiErr, ok := err.(*memux.APIError); ok {
        fmt.Printf("API 错误: %d - %s\n", apiErr.StatusCode, apiErr.Message)
    } else {
        fmt.Printf("其他错误: %v\n", err)
    }
    return
}
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 相关链接

- [MemU 官网](https://memu.so)
- [MemU 文档](https://docs.memu.so)
- [API 文档](https://api.memu.so/docs)

