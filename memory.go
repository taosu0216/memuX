package memuX

import "fmt"

const (
	// DefaultUserID 默认用户 ID
	DefaultUserID = "user001"
	// DefaultUserName 默认用户名称
	DefaultUserName = "Default User"
	// DefaultAgentID 默认代理 ID
	DefaultAgentID = "agent001"
	// DefaultAgentName 默认代理名称
	DefaultAgentName = "Default Agent"
)

// Memorize 创建一个记忆任务
// 这是一个异步操作，返回一个 task_id 用于跟踪状态
func (c *Client) Memorize(req *MemorizeRequest) (*MemorizeResponse, error) {
	// 设置默认值
	if req.UserID == "" {
		req.UserID = DefaultUserID
	}
	if req.UserName == "" {
		req.UserName = DefaultUserName
	}
	if req.AgentID == "" {
		req.AgentID = DefaultAgentID
	}
	if req.AgentName == "" {
		req.AgentName = DefaultAgentName
	}

	// 如果提供了 Messages，自动转换为 Conversation
	if len(req.Messages) > 0 {
		if req.Conversation == nil && req.ConversationText == "" {
			req.Conversation = req.Messages
		}
	}

	// 验证必须有 conversation_text 或 conversation
	if req.ConversationText == "" && len(req.Conversation) == 0 {
		return nil, fmt.Errorf("必须提供 conversation_text 或 conversation（或 messages）")
	}

	var resp MemorizeResponse
	err := c.doRequest("POST", "/memory/memorize", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetMemorizeStatus 获取记忆任务的状态
func (c *Client) GetMemorizeStatus(taskID string) (*TaskStatusResponse, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task_id 是必需的")
	}

	var resp TaskStatusResponse
	path := fmt.Sprintf("/memory/memorize/status/%s", taskID)
	err := c.doRequest("GET", path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// DeleteMemory 删除记忆
func (c *Client) DeleteMemory(req *DeleteMemoryRequest) (*DeleteMemoryResponse, error) {
	if req.UserID == "" {
		req.UserID = DefaultUserID
	}

	var resp DeleteMemoryResponse
	err := c.doRequest("POST", "/memory/delete", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// RetrieveDefaultCategories 检索默认类别的记忆
func (c *Client) RetrieveDefaultCategories(req *RetrieveDefaultCategoriesRequest) (*RetrieveDefaultCategoriesResponse, error) {
	if req.UserID == "" {
		req.UserID = DefaultUserID
	}

	var resp RetrieveDefaultCategoriesResponse
	err := c.doRequest("POST", "/memory/retrieve/default-categories", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// RetrieveRelatedMemory 检索相关的记忆项目
func (c *Client) RetrieveRelatedMemory(req *RetrieveRelatedMemoryRequest) (*RetrieveRelatedMemoryResponse, error) {
	if req.UserID == "" {
		req.UserID = DefaultUserID
	}
	if req.Query == "" {
		return nil, fmt.Errorf("query 是必需的")
	}

	var resp RetrieveRelatedMemoryResponse
	err := c.doRequest("POST", "/memory/retrieve/related-memory-items", req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
