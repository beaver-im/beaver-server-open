/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// beaver-ai（ai_rpc）S2S 出入参类型
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package ai

// AgentItem 是渠道无关的 AI 编排定义（agents 表线格式）。
// 唯一真相源在 beaver-ai；knowledge_ids 由 agent_knowledge_bindings 组装后返回，不回写本表。
type AgentItem struct {
	Id               uint64 `json:"id,omitempty"`
	AgentID          string `json:"agent_id,omitempty"`
	Name             string `json:"name,omitempty"`
	Description      string `json:"description,omitempty"`
	OwnerUserId      string `json:"owner_user_id,omitempty"`
	Source           string `json:"source,omitempty"`
	Runtime          string `json:"runtime,omitempty"`
	SystemPrompt     string `json:"system_prompt,omitempty"`
	LlmModelId       string `json:"llm_model_id,omitempty"`
	ModelParams      string `json:"model_params,omitempty"`
	Tools            string `json:"tools,omitempty"`
	McpServerIds     string `json:"mcp_server_ids,omitempty"`
	KnowledgeIds     string `json:"knowledge_ids,omitempty"`
	OpeningMessage   string `json:"opening_message,omitempty"`
	OpeningQuestions string `json:"opening_questions,omitempty"`
	Variables        string `json:"variables,omitempty"`
	WorkflowConfig   string `json:"workflow_config,omitempty"`
	Status           int32  `json:"status,omitempty"`
	Sort             int32  `json:"sort,omitempty"`
	Version          int64  `json:"version,omitempty"`
	CreatedBy        string `json:"created_by,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

type AgentCredentialItem struct {
	Id            uint64 `json:"id,omitempty"`
	CredentialId  string `json:"credential_id,omitempty"`
	Name          string `json:"name,omitempty"`
	ModelService  string `json:"model_service,omitempty"`
	ChannelType   string `json:"channel_type,omitempty"`
	BaseUrl       string `json:"base_url,omitempty"`
	KeyHint       string `json:"key_hint,omitempty"`
	KeyConfigured bool   `json:"key_configured,omitempty"`
	Scope         string `json:"scope,omitempty"`
	UserId        string `json:"user_id,omitempty"`
	Sort          int32  `json:"sort,omitempty"`
	Status        int32  `json:"status,omitempty"`
}

type AgentMcpServerItem struct {
	Id          uint64 `json:"id,omitempty"`
	McpServerId string `json:"mcp_server_id,omitempty"`
	Name        string `json:"name,omitempty"`
	ServerName  string `json:"server_name,omitempty"`
	Transport   string `json:"transport,omitempty"`
	Config      string `json:"config,omitempty"`
	Tools       string `json:"tools,omitempty"`
	Status      int32  `json:"status,omitempty"`
	Source      string `json:"source,omitempty"`
	UserId      string `json:"user_id,omitempty"`
}

type AgentModelItem struct {
	Id                 uint64 `json:"id,omitempty"`
	ModelId            string `json:"model_id,omitempty"`
	Source             string `json:"source,omitempty"`
	UserId             string `json:"user_id,omitempty"`
	Name               string `json:"name,omitempty"`
	Provider           string `json:"provider,omitempty"`
	ModelName          string `json:"model_name,omitempty"`
	Endpoint           string `json:"endpoint,omitempty"`
	ApiKey             string `json:"api_key,omitempty"`
	ContextWindow      int64  `json:"context_window,omitempty"`
	MaxOutputTokens    int32  `json:"max_output_tokens,omitempty"`
	InputModalities    string `json:"input_modalities,omitempty"`
	OutputModalities   string `json:"output_modalities,omitempty"`
	MaxTokensFlash     int32  `json:"max_tokens_flash,omitempty"`
	MaxTokensLow       int32  `json:"max_tokens_low,omitempty"`
	MaxTokensMedium    int32  `json:"max_tokens_medium,omitempty"`
	MaxTokensHigh      int32  `json:"max_tokens_high,omitempty"`
	InstructionRole    string `json:"instruction_role,omitempty"`
	SupportsThinking   bool   `json:"supports_thinking,omitempty"`
	ThinkingCanDisable bool   `json:"thinking_can_disable,omitempty"`
	ThinkingLevels     string `json:"thinking_levels,omitempty"`
	SupportsTools      bool   `json:"supports_tools,omitempty"`
	SupportsVision     bool   `json:"supports_vision,omitempty"`
	Sort               int32  `json:"sort,omitempty"`
	Status             int32  `json:"status,omitempty"`
	CredentialId       string `json:"credential_id,omitempty"`
	ChannelName        string `json:"channel_name,omitempty"`
	ChannelType        string `json:"channel_type,omitempty"`
}

type AgentToolItem struct {
	Id          uint64 `json:"id,omitempty"`
	ToolId      string `json:"tool_id,omitempty"`
	Name        string `json:"name,omitempty"`
	ToolType    string `json:"tool_type,omitempty"`
	Config      string `json:"config,omitempty"`
	Status      int32  `json:"status,omitempty"`
	Sort        int32  `json:"sort,omitempty"`
	Source      string `json:"source,omitempty"`
	UserId      string `json:"user_id,omitempty"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version,omitempty"`
	SkillMd     string `json:"skill_md,omitempty"`
	FileName    string `json:"file_name,omitempty"`
}

// AiAssistantItem 只是 scene ↔ agent_id 的绑定，编排字段一律去 GetAgent 取。
type AiAssistantItem struct {
	Scene    string `json:"scene,omitempty"`
	AgentID  string `json:"agent_id,omitempty"`
	Name     string `json:"name,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Version  int64  `json:"version,omitempty"`
}

type CreateAgentReq struct {
	AgentID          string `json:"agent_id,omitempty"`
	Name             string `json:"name,omitempty"`
	Description      string `json:"description,omitempty"`
	OwnerUserId      string `json:"owner_user_id,omitempty"`
	Source           string `json:"source,omitempty"`
	Runtime          string `json:"runtime,omitempty"`
	SystemPrompt     string `json:"system_prompt,omitempty"`
	LlmModelId       string `json:"llm_model_id,omitempty"`
	ModelParams      string `json:"model_params,omitempty"`
	Tools            string `json:"tools,omitempty"`
	McpServerIds     string `json:"mcp_server_ids,omitempty"`
	KnowledgeIds     string `json:"knowledge_ids,omitempty"`
	OpeningMessage   string `json:"opening_message,omitempty"`
	OpeningQuestions string `json:"opening_questions,omitempty"`
	Variables        string `json:"variables,omitempty"`
	WorkflowConfig   string `json:"workflow_config,omitempty"`
	Status           int32  `json:"status,omitempty"`
	Sort             int32  `json:"sort,omitempty"`
	CreatedBy        string `json:"created_by,omitempty"`
}

type CreateAgentRes struct {
	AgentID string `json:"agent_id,omitempty"`
}

type CreateAgentCredentialReq struct {
	Name         string `json:"name,omitempty"`
	ModelService string `json:"model_service,omitempty"`
	ChannelType  string `json:"channel_type,omitempty"`
	BaseUrl      string `json:"base_url,omitempty"`
	ApiKey       string `json:"api_key,omitempty"`
	Scope        string `json:"scope,omitempty"`
	UserId       string `json:"user_id,omitempty"`
	Sort         int32  `json:"sort,omitempty"`
	Status       int32  `json:"status,omitempty"`
}

type CreateAgentCredentialRes struct {
	CredentialId string `json:"credential_id,omitempty"`
}

type CreateAgentMcpServerReq struct {
	Name       string `json:"name,omitempty"`
	ServerName string `json:"server_name,omitempty"`
	Transport  string `json:"transport,omitempty"`
	Config     string `json:"config,omitempty"`
	Tools      string `json:"tools,omitempty"`
	Status     int32  `json:"status,omitempty"`
	Source     string `json:"source,omitempty"`
	UserId     string `json:"user_id,omitempty"`
}

type CreateAgentMcpServerRes struct {
	McpServerId string `json:"mcp_server_id,omitempty"`
}

type CreateAgentModelReq struct {
	Name               string `json:"name,omitempty"`
	Source             string `json:"source,omitempty"`
	UserId             string `json:"user_id,omitempty"`
	CredentialId       string `json:"credential_id,omitempty"`
	ModelName          string `json:"model_name,omitempty"`
	ContextWindow      int64  `json:"context_window,omitempty"`
	MaxOutputTokens    int32  `json:"max_output_tokens,omitempty"`
	InputModalities    string `json:"input_modalities,omitempty"`
	OutputModalities   string `json:"output_modalities,omitempty"`
	MaxTokensFlash     int32  `json:"max_tokens_flash,omitempty"`
	MaxTokensLow       int32  `json:"max_tokens_low,omitempty"`
	MaxTokensMedium    int32  `json:"max_tokens_medium,omitempty"`
	MaxTokensHigh      int32  `json:"max_tokens_high,omitempty"`
	InstructionRole    string `json:"instruction_role,omitempty"`
	SupportsThinking   bool   `json:"supports_thinking,omitempty"`
	ThinkingCanDisable bool   `json:"thinking_can_disable,omitempty"`
	ThinkingLevels     string `json:"thinking_levels,omitempty"`
	SupportsTools      bool   `json:"supports_tools,omitempty"`
	SupportsVision     bool   `json:"supports_vision,omitempty"`
	Sort               int32  `json:"sort,omitempty"`
	Status             int32  `json:"status,omitempty"`
}

type CreateAgentModelRes struct {
	ModelId string `json:"model_id,omitempty"`
}

type CreateAgentToolReq struct {
	Name        string `json:"name,omitempty"`
	ToolType    string `json:"tool_type,omitempty"`
	Config      string `json:"config,omitempty"`
	Status      int32  `json:"status,omitempty"`
	Sort        int32  `json:"sort,omitempty"`
	Source      string `json:"source,omitempty"`
	UserId      string `json:"user_id,omitempty"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version,omitempty"`
	SkillMd     string `json:"skill_md,omitempty"`
	FileName    string `json:"file_name,omitempty"`
}

type CreateAgentToolRes struct {
	ToolId string `json:"tool_id,omitempty"`
}

type CreateCollectionReq struct {
	ParentId    string `json:"parent_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Kind        string `json:"kind,omitempty"`
	AclMode     string `json:"acl_mode,omitempty"`
	IndexConfig string `json:"index_config,omitempty"`
	Description string `json:"description,omitempty"`
	Status      int32  `json:"status,omitempty"`
	Sort        int32  `json:"sort,omitempty"`
}

type CreateCollectionRes struct {
	CollectionId string `json:"collection_id,omitempty"`
}

type CreateDocumentReq struct {
	CollectionId string `json:"collection_id,omitempty"`
	Title        string `json:"title,omitempty"`
	MediaType    string `json:"media_type,omitempty"`
	DocType      string `json:"doc_type,omitempty"`
	ContentText  string `json:"content_text,omitempty"`
	MetadataText string `json:"metadata_text,omitempty"`
	RagEnabled   bool   `json:"rag_enabled,omitempty"`
	SourceType   string `json:"source_type,omitempty"`
	SourceDocId  string `json:"source_doc_id,omitempty"`
	SyncMode     string `json:"sync_mode,omitempty"`
	SyncInterval int32  `json:"sync_interval,omitempty"`
}

type CreateDocumentRes struct {
	DocumentId string `json:"document_id,omitempty"`
}

type DeleteAgentReq struct {
	AgentID string `json:"agent_id,omitempty"`
}

type DeleteAgentRes struct {
}

type DeleteAgentCredentialReq struct {
	CredentialId string `json:"credential_id,omitempty"`
}

type DeleteAgentCredentialRes struct {
}

type DeleteAgentMcpServerReq struct {
	McpServerId string `json:"mcp_server_id,omitempty"`
}

type DeleteAgentMcpServerRes struct {
}

type DeleteAgentModelReq struct {
	ModelId string `json:"model_id,omitempty"`
	Source  string `json:"source,omitempty"`
	UserId  string `json:"user_id,omitempty"`
}

type DeleteAgentModelRes struct {
}

type DeleteAgentToolReq struct {
	ToolId string `json:"tool_id,omitempty"`
}

type DeleteAgentToolRes struct {
}

type DeleteCollectionReq struct {
	CollectionId string `json:"collection_id,omitempty"`
}

type DeleteCollectionRes struct {
}

type DeleteDocumentReq struct {
	DocumentId string `json:"document_id,omitempty"`
}

type DeleteDocumentRes struct {
}

type GetAgentReq struct {
	AgentID string `json:"agent_id,omitempty"`
	Scene   string `json:"scene,omitempty"`
}

type GetAgentRes struct {
	Agent *AgentItem `json:"agent,omitempty"`
}

type GetAgentMcpServerReq struct {
	McpServerId string `json:"mcp_server_id,omitempty"`
}

type GetAgentMcpServerRes struct {
	Server *AgentMcpServerItem `json:"server,omitempty"`
}

type GetAgentModelReq struct {
	ModelId     string `json:"model_id,omitempty"`
	ModelSource string `json:"model_source,omitempty"`
	UserId      string `json:"user_id,omitempty"`
}

type GetAgentModelRes struct {
	Model *AgentModelItem `json:"model,omitempty"`
}

type GetAgentToolReq struct {
	ToolId string `json:"tool_id,omitempty"`
}

type GetAgentToolRes struct {
	Tool *AgentToolItem `json:"tool,omitempty"`
}

type GetAiAssistantReq struct {
	Scene string `json:"scene,omitempty"`
}

type GetAiAssistantRes struct {
	Assistant *AiAssistantItem `json:"assistant,omitempty"`
}

type GetCollectionReq struct {
	CollectionId string `json:"collection_id,omitempty"`
}

type GetCollectionRes struct {
	Collection *KnowledgeCollectionItem `json:"collection,omitempty"`
}

type GetDocumentReq struct {
	DocumentId string `json:"document_id,omitempty"`
}

type GetDocumentRes struct {
	Document *KnowledgeDocumentItem `json:"document,omitempty"`
}

type GetLatestWorkspaceReq struct {
	UserId   string `json:"user_id,omitempty"`
	DeviceId string `json:"device_id,omitempty"`
}

type GetLatestWorkspaceRes struct {
	Id       string `json:"id,omitempty"`
	UserId   string `json:"user_id,omitempty"`
	DeviceId string `json:"device_id,omitempty"`
	Name     string `json:"name,omitempty"`
	Path     string `json:"path,omitempty"`
	Version  int64  `json:"version,omitempty"`
}

type KnowledgeCollectionItem struct {
	Id           uint64 `json:"id,omitempty"`
	CollectionId string `json:"collection_id,omitempty"`
	ParentId     string `json:"parent_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Kind         string `json:"kind,omitempty"`
	StorageRef   string `json:"storage_ref,omitempty"`
	AclMode      string `json:"acl_mode,omitempty"`
	IndexConfig  string `json:"index_config,omitempty"`
	Description  string `json:"description,omitempty"`
	OwnerUserId  string `json:"owner_user_id,omitempty"`
	Status       int32  `json:"status,omitempty"`
	Sort         int32  `json:"sort,omitempty"`
}

type KnowledgeDocumentItem struct {
	Id              uint64 `json:"id,omitempty"`
	DocumentId      string `json:"document_id,omitempty"`
	CollectionId    string `json:"collection_id,omitempty"`
	Title           string `json:"title,omitempty"`
	MediaType       string `json:"media_type,omitempty"`
	DocType         string `json:"doc_type,omitempty"`
	ByteSize        int64  `json:"byte_size,omitempty"`
	MetadataText    string `json:"metadata_text,omitempty"`
	RagEnabled      bool   `json:"rag_enabled,omitempty"`
	IndexStatus     string `json:"index_status,omitempty"`
	IndexRetryCount int32  `json:"index_retry_count,omitempty"`
	IndexError      string `json:"index_error,omitempty"`
	IndexedAt       string `json:"indexed_at,omitempty"`
	Status          int32  `json:"status,omitempty"`
	SourceType      string `json:"source_type,omitempty"`
	SourceDocId     string `json:"source_doc_id,omitempty"`
	SourceRevision  string `json:"source_revision,omitempty"`
	SyncMode        string `json:"sync_mode,omitempty"`
	SyncInterval    int32  `json:"sync_interval,omitempty"`
	LastSyncedAt    string `json:"last_synced_at,omitempty"`
}

type KnowledgeHit struct {
	DocumentId   string  `json:"document_id,omitempty"`
	Title        string  `json:"title,omitempty"`
	ChunkIndex   int32   `json:"chunk_index,omitempty"`
	Content      string  `json:"content,omitempty"`
	Score        float64 `json:"score,omitempty"`
	CollectionId string  `json:"collection_id,omitempty"`
}

type ListAgentsReq struct {
	Source   string `json:"source,omitempty"`
	Runtime  string `json:"runtime,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
}

type ListAgentsRes struct {
	Total  int64        `json:"total,omitempty"`
	Agents []*AgentItem `json:"agents,omitempty"`
}

type ListAgentCredentialsReq struct {
	Scope  string `json:"scope,omitempty"`
	UserId string `json:"user_id,omitempty"`
	Status int32  `json:"status,omitempty"`
}

type ListAgentCredentialsRes struct {
	Credentials []*AgentCredentialItem `json:"credentials,omitempty"`
}

type ListAgentMcpServersReq struct {
	Status int32  `json:"status,omitempty"`
	Source string `json:"source,omitempty"`
}

type ListAgentMcpServersRes struct {
	Servers []*AgentMcpServerItem `json:"servers,omitempty"`
}

type ListAgentModelsReq struct {
	Source   string `json:"source,omitempty"`
	UserId   string `json:"user_id,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
}

type ListAgentModelsRes struct {
	Total  int64             `json:"total,omitempty"`
	Models []*AgentModelItem `json:"models,omitempty"`
}

type ListAgentToolsReq struct {
	Status int32  `json:"status,omitempty"`
	Source string `json:"source,omitempty"`
}

type ListAgentToolsRes struct {
	Tools []*AgentToolItem `json:"tools,omitempty"`
}

type ListCollectionsReq struct {
	Status   int32 `json:"status,omitempty"`
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
}

type ListCollectionsRes struct {
	Total       int64                      `json:"total,omitempty"`
	Collections []*KnowledgeCollectionItem `json:"collections,omitempty"`
}

type ListDocumentsReq struct {
	CollectionId string `json:"collection_id,omitempty"`
	IndexStatus  string `json:"index_status,omitempty"`
	Status       int32  `json:"status,omitempty"`
	Page         int32  `json:"page,omitempty"`
	PageSize     int32  `json:"page_size,omitempty"`
}

type ListDocumentsRes struct {
	Total     int64                    `json:"total,omitempty"`
	Documents []*KnowledgeDocumentItem `json:"documents,omitempty"`
}

type ListWorkspacesByUserReq struct {
	UserId string `json:"user_id,omitempty"`
}

type ListWorkspacesByUserRes struct {
	Workspaces []*GetLatestWorkspaceRes `json:"workspaces,omitempty"`
}

type ReindexDocumentReq struct {
	DocumentId string `json:"document_id,omitempty"`
}

type ReindexDocumentRes struct {
}

type RetrieveCollectionReq struct {
	CollectionId string `json:"collection_id,omitempty"`
	Query        string `json:"query,omitempty"`
	TopK         int32  `json:"top_k,omitempty"`
}

type RetrieveCollectionRes struct {
	Hits   []*KnowledgeHit `json:"hits,omitempty"`
	Notice string          `json:"notice,omitempty"`
}

type SaveAiAssistantReq struct {
	Scene   string `json:"scene,omitempty"`
	AgentID string `json:"agent_id,omitempty"`
	Name    string `json:"name,omitempty"`
	Status  int32  `json:"status,omitempty"`
}

type SaveAiAssistantRes struct {
}

type SaveWorkspacePathReq struct {
	UserId      string `json:"user_id,omitempty"`
	DeviceId    string `json:"device_id,omitempty"`
	WorkspaceId string `json:"workspace_id,omitempty"`
	Path        string `json:"path,omitempty"`
}

type SaveWorkspacePathRes struct {
	Path string `json:"path,omitempty"`
}

type SearchKnowledgeReq struct {
	AgentID string `json:"agent_id,omitempty"`
	Scene   string `json:"scene,omitempty"`
	Query   string `json:"query,omitempty"`
	TopK    int32  `json:"top_k,omitempty"`
	UserId  string `json:"user_id,omitempty"`
}

type SearchKnowledgeRes struct {
	Hits []*KnowledgeHit `json:"hits,omitempty"`
}

type UpdateAgentReq struct {
	AgentID          string `json:"agent_id,omitempty"`
	Name             string `json:"name,omitempty"`
	Description      string `json:"description,omitempty"`
	Source           string `json:"source,omitempty"`
	Runtime          string `json:"runtime,omitempty"`
	SystemPrompt     string `json:"system_prompt,omitempty"`
	LlmModelId       string `json:"llm_model_id,omitempty"`
	ModelParams      string `json:"model_params,omitempty"`
	Tools            string `json:"tools,omitempty"`
	McpServerIds     string `json:"mcp_server_ids,omitempty"`
	KnowledgeIds     string `json:"knowledge_ids,omitempty"`
	OpeningMessage   string `json:"opening_message,omitempty"`
	OpeningQuestions string `json:"opening_questions,omitempty"`
	Variables        string `json:"variables,omitempty"`
	WorkflowConfig   string `json:"workflow_config,omitempty"`
	Status           int32  `json:"status,omitempty"`
	Sort             int32  `json:"sort,omitempty"`
	Version          int64  `json:"version,omitempty"`
}

type UpdateAgentRes struct {
}

type UpdateAgentCredentialReq struct {
	CredentialId string `json:"credential_id,omitempty"`
	Name         string `json:"name,omitempty"`
	ModelService string `json:"model_service,omitempty"`
	ChannelType  string `json:"channel_type,omitempty"`
	BaseUrl      string `json:"base_url,omitempty"`
	ApiKey       string `json:"api_key,omitempty"`
	Sort         int32  `json:"sort,omitempty"`
	Status       int32  `json:"status,omitempty"`
}

type UpdateAgentCredentialRes struct {
}

type UpdateAgentMcpServerReq struct {
	McpServerId string `json:"mcp_server_id,omitempty"`
	Name        string `json:"name,omitempty"`
	ServerName  string `json:"server_name,omitempty"`
	Transport   string `json:"transport,omitempty"`
	Config      string `json:"config,omitempty"`
	Tools       string `json:"tools,omitempty"`
	Status      int32  `json:"status,omitempty"`
}

type UpdateAgentMcpServerRes struct {
}

type UpdateAgentModelReq struct {
	ModelId            string `json:"model_id,omitempty"`
	Name               string `json:"name,omitempty"`
	CredentialId       string `json:"credential_id,omitempty"`
	ModelName          string `json:"model_name,omitempty"`
	ContextWindow      int64  `json:"context_window,omitempty"`
	MaxOutputTokens    int32  `json:"max_output_tokens,omitempty"`
	InputModalities    string `json:"input_modalities,omitempty"`
	OutputModalities   string `json:"output_modalities,omitempty"`
	MaxTokensFlash     int32  `json:"max_tokens_flash,omitempty"`
	MaxTokensLow       int32  `json:"max_tokens_low,omitempty"`
	MaxTokensMedium    int32  `json:"max_tokens_medium,omitempty"`
	MaxTokensHigh      int32  `json:"max_tokens_high,omitempty"`
	InstructionRole    string `json:"instruction_role,omitempty"`
	SupportsThinking   bool   `json:"supports_thinking,omitempty"`
	ThinkingCanDisable bool   `json:"thinking_can_disable,omitempty"`
	ThinkingLevels     string `json:"thinking_levels,omitempty"`
	SupportsTools      bool   `json:"supports_tools,omitempty"`
	SupportsVision     bool   `json:"supports_vision,omitempty"`
	Sort               int32  `json:"sort,omitempty"`
	Status             int32  `json:"status,omitempty"`
}

type UpdateAgentModelRes struct {
}

type UpdateAgentToolReq struct {
	ToolId      string `json:"tool_id,omitempty"`
	Name        string `json:"name,omitempty"`
	ToolType    string `json:"tool_type,omitempty"`
	Config      string `json:"config,omitempty"`
	Status      int32  `json:"status,omitempty"`
	Sort        int32  `json:"sort,omitempty"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version,omitempty"`
	SkillMd     string `json:"skill_md,omitempty"`
	FileName    string `json:"file_name,omitempty"`
}

type UpdateAgentToolRes struct {
}

type UpdateCollectionReq struct {
	CollectionId string `json:"collection_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Kind         string `json:"kind,omitempty"`
	AclMode      string `json:"acl_mode,omitempty"`
	IndexConfig  string `json:"index_config,omitempty"`
	Description  string `json:"description,omitempty"`
	Status       int32  `json:"status,omitempty"`
	Sort         int32  `json:"sort,omitempty"`
}

type UpdateCollectionRes struct {
}

type UpdateDocumentReq struct {
	DocumentId   string `json:"document_id,omitempty"`
	Title        string `json:"title,omitempty"`
	DocType      string `json:"doc_type,omitempty"`
	ContentText  string `json:"content_text,omitempty"`
	MetadataText string `json:"metadata_text,omitempty"`
	RagEnabled   bool   `json:"rag_enabled,omitempty"`
	Status       int32  `json:"status,omitempty"`
	SourceDocId  string `json:"source_doc_id,omitempty"`
	SyncMode     string `json:"sync_mode,omitempty"`
	SyncInterval int32  `json:"sync_interval,omitempty"`
}

type UpdateDocumentRes struct {
}

type UpsertWorkspaceReq struct {
	UserId      string `json:"user_id,omitempty"`
	DeviceId    string `json:"device_id,omitempty"`
	WorkspaceId string `json:"workspace_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Path        string `json:"path,omitempty"`
}

type UpsertWorkspaceRes struct {
}
