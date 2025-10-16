package memuX

// MemoryType 定义记忆类型
type MemoryType string

const (
	// MemoryTypeUser 用户记忆
	MemoryTypeUser MemoryType = "user"
	// MemoryTypeAgent 代理记忆
	MemoryTypeAgent MemoryType = "agent"
)

// MemorizeRequest 记忆请求
type MemorizeRequest struct {
	UserID           string                 `json:"user_id"`
	UserName         string                 `json:"user_name"`
	AgentID          string                 `json:"agent_id"`
	AgentName        string                 `json:"agent_name"`
	SessionID        string                 `json:"session_id,omitempty"`
	ConversationText string                 `json:"conversation_text,omitempty"`
	Conversation     []Message              `json:"conversation,omitempty"`
	Messages         []Message              `json:"-"` // 仅用于便捷输入，不发送到 API
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	AutoSummary      *bool                  `json:"auto_summary,omitempty"`
}

// Message 消息结构
type Message struct {
	Role      string                 `json:"role"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp int64                  `json:"timestamp,omitempty"`
}

// MemorizeResponse 记忆响应
type MemorizeResponse struct {
	TaskID    string `json:"task_id"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

// TaskStatusResponse 任务状态响应
type TaskStatusResponse struct {
	TaskID      string `json:"task_id"`
	Status      string `json:"status"`
	Progress    int    `json:"progress,omitempty"`
	Message     string `json:"message,omitempty"`
	Error       string `json:"error,omitempty"`
	CompletedAt int64  `json:"completed_at,omitempty"`
}

// DeleteMemoryRequest 删除记忆请求
type DeleteMemoryRequest struct {
	UserID     string     `json:"user_id"`
	AgentID    string     `json:"agent_id,omitempty"`
	SessionID  string     `json:"session_id,omitempty"`
	MemoryType MemoryType `json:"memory_type,omitempty"`
	MemoryIDs  []string   `json:"memory_ids,omitempty"`
	BeforeTime int64      `json:"before_time,omitempty"`
	Categories []string   `json:"categories,omitempty"`
	DeleteAll  bool       `json:"delete_all,omitempty"`
}

// DeleteMemoryResponse 删除记忆响应
type DeleteMemoryResponse struct {
	Success      bool   `json:"success"`
	DeletedCount int    `json:"deleted_count"`
	Message      string `json:"message,omitempty"`
}

// RetrieveDefaultCategoriesRequest 检索默认类别请求
type RetrieveDefaultCategoriesRequest struct {
	UserID    string  `json:"user_id"`
	AgentID   string  `json:"agent_id,omitempty"`
	SessionID string  `json:"session_id,omitempty"`
	Query     string  `json:"query,omitempty"`
	Limit     int     `json:"limit,omitempty"`
	Filter    *Filter `json:"filter,omitempty"`
}

// RetrieveRelatedMemoryRequest 检索相关记忆请求
type RetrieveRelatedMemoryRequest struct {
	UserID     string   `json:"user_id"`
	AgentID    string   `json:"agent_id,omitempty"`
	SessionID  string   `json:"session_id,omitempty"`
	Query      string   `json:"query"`
	Categories []string `json:"categories,omitempty"`
	Limit      int      `json:"limit,omitempty"`
	Filter     *Filter  `json:"filter,omitempty"`
}

// Filter 过滤条件
type Filter struct {
	StartTime  int64                  `json:"start_time,omitempty"`
	EndTime    int64                  `json:"end_time,omitempty"`
	MemoryType MemoryType             `json:"memory_type,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// MemoryCategory 记忆类别
type MemoryCategory struct {
	Category    string       `json:"category"`
	Description string       `json:"description,omitempty"`
	Items       []MemoryItem `json:"items,omitempty"`
	Count       int          `json:"count,omitempty"`
}

// MemoryItem 记忆项目
type MemoryItem struct {
	ID         string                 `json:"id"`
	Content    string                 `json:"content"`
	Category   string                 `json:"category,omitempty"`
	MemoryType MemoryType             `json:"memory_type,omitempty"`
	Importance float64                `json:"importance,omitempty"`
	Relevance  float64                `json:"relevance,omitempty"`
	Timestamp  int64                  `json:"timestamp,omitempty"`
	SessionID  string                 `json:"session_id,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// RetrieveDefaultCategoriesResponse 检索默认类别响应
type RetrieveDefaultCategoriesResponse struct {
	Categories []MemoryCategory `json:"categories"`
	Total      int              `json:"total,omitempty"`
}

// RetrieveRelatedMemoryResponse 检索相关记忆响应
type RetrieveRelatedMemoryResponse struct {
	Items []MemoryItem `json:"items"`
	Total int          `json:"total,omitempty"`
}
