package ai

type HistoryTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Message string        `json:"message"`
	History []HistoryTurn `json:"history"`
}

type ChatResponse struct {
	Reply        string `json:"reply"`
	SourceTier   string `json:"source_tier"`
	ModelUsed    string `json:"model_used,omitempty"`
	NeedClientAI bool   `json:"need_client_ai"`
	SystemPrompt string `json:"system_prompt,omitempty"`
}
