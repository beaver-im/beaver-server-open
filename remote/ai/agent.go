/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// AI 服务（beaver-ai）S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /beaver-ai/api/ai/{aiconfig|aiknowledge}/v1/<action>，
// 信封 result 解成 types/remote/ai 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package ai

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	aitype "github.com/beaver-im/beaver-server-open/types/remote/ai"
)

func GetAgentApi(ctx context.Context, header http.Header, in *aitype.GetAgentReq) (*aitype.GetAgentRes, error) {
	return Post[aitype.GetAgentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_agent", header, in)
}

func ListAgentsApi(ctx context.Context, header http.Header, in *aitype.ListAgentsReq) (*aitype.ListAgentsRes, error) {
	return Post[aitype.ListAgentsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_agents", header, in)
}

func CreateAgentApi(ctx context.Context, header http.Header, in *aitype.CreateAgentReq) (*aitype.CreateAgentRes, error) {
	return Post[aitype.CreateAgentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/create_agent", header, in)
}

func UpdateAgentApi(ctx context.Context, header http.Header, in *aitype.UpdateAgentReq) (*aitype.UpdateAgentRes, error) {
	return Post[aitype.UpdateAgentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/update_agent", header, in)
}

func DeleteAgentApi(ctx context.Context, header http.Header, in *aitype.DeleteAgentReq) (*aitype.DeleteAgentRes, error) {
	return Post[aitype.DeleteAgentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/delete_agent", header, in)
}

func GetAgentModelApi(ctx context.Context, header http.Header, in *aitype.GetAgentModelReq) (*aitype.GetAgentModelRes, error) {
	return Post[aitype.GetAgentModelRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_agent_model", header, in)
}

func ListAgentModelsApi(ctx context.Context, header http.Header, in *aitype.ListAgentModelsReq) (*aitype.ListAgentModelsRes, error) {
	return Post[aitype.ListAgentModelsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_agent_models", header, in)
}

func CreateAgentModelApi(ctx context.Context, header http.Header, in *aitype.CreateAgentModelReq) (*aitype.CreateAgentModelRes, error) {
	return Post[aitype.CreateAgentModelRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/create_agent_model", header, in)
}

func UpdateAgentModelApi(ctx context.Context, header http.Header, in *aitype.UpdateAgentModelReq) (*aitype.UpdateAgentModelRes, error) {
	return Post[aitype.UpdateAgentModelRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/update_agent_model", header, in)
}

func DeleteAgentModelApi(ctx context.Context, header http.Header, in *aitype.DeleteAgentModelReq) (*aitype.DeleteAgentModelRes, error) {
	return Post[aitype.DeleteAgentModelRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/delete_agent_model", header, in)
}

func ListAgentCredentialsApi(ctx context.Context, header http.Header, in *aitype.ListAgentCredentialsReq) (*aitype.ListAgentCredentialsRes, error) {
	return Post[aitype.ListAgentCredentialsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_agent_credentials", header, in)
}

func CreateAgentCredentialApi(ctx context.Context, header http.Header, in *aitype.CreateAgentCredentialReq) (*aitype.CreateAgentCredentialRes, error) {
	return Post[aitype.CreateAgentCredentialRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/create_agent_credential", header, in)
}

func UpdateAgentCredentialApi(ctx context.Context, header http.Header, in *aitype.UpdateAgentCredentialReq) (*aitype.UpdateAgentCredentialRes, error) {
	return Post[aitype.UpdateAgentCredentialRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/update_agent_credential", header, in)
}

func DeleteAgentCredentialApi(ctx context.Context, header http.Header, in *aitype.DeleteAgentCredentialReq) (*aitype.DeleteAgentCredentialRes, error) {
	return Post[aitype.DeleteAgentCredentialRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/delete_agent_credential", header, in)
}

func GetAgentToolApi(ctx context.Context, header http.Header, in *aitype.GetAgentToolReq) (*aitype.GetAgentToolRes, error) {
	return Post[aitype.GetAgentToolRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_agent_tool", header, in)
}

func ListAgentToolsApi(ctx context.Context, header http.Header, in *aitype.ListAgentToolsReq) (*aitype.ListAgentToolsRes, error) {
	return Post[aitype.ListAgentToolsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_agent_tools", header, in)
}

func CreateAgentToolApi(ctx context.Context, header http.Header, in *aitype.CreateAgentToolReq) (*aitype.CreateAgentToolRes, error) {
	return Post[aitype.CreateAgentToolRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/create_agent_tool", header, in)
}

func UpdateAgentToolApi(ctx context.Context, header http.Header, in *aitype.UpdateAgentToolReq) (*aitype.UpdateAgentToolRes, error) {
	return Post[aitype.UpdateAgentToolRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/update_agent_tool", header, in)
}

func DeleteAgentToolApi(ctx context.Context, header http.Header, in *aitype.DeleteAgentToolReq) (*aitype.DeleteAgentToolRes, error) {
	return Post[aitype.DeleteAgentToolRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/delete_agent_tool", header, in)
}

func GetAgentMcpServerApi(ctx context.Context, header http.Header, in *aitype.GetAgentMcpServerReq) (*aitype.GetAgentMcpServerRes, error) {
	return Post[aitype.GetAgentMcpServerRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_agent_mcp_server", header, in)
}

func ListAgentMcpServersApi(ctx context.Context, header http.Header, in *aitype.ListAgentMcpServersReq) (*aitype.ListAgentMcpServersRes, error) {
	return Post[aitype.ListAgentMcpServersRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_agent_mcp_servers", header, in)
}

func CreateAgentMcpServerApi(ctx context.Context, header http.Header, in *aitype.CreateAgentMcpServerReq) (*aitype.CreateAgentMcpServerRes, error) {
	return Post[aitype.CreateAgentMcpServerRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/create_agent_mcp_server", header, in)
}

func UpdateAgentMcpServerApi(ctx context.Context, header http.Header, in *aitype.UpdateAgentMcpServerReq) (*aitype.UpdateAgentMcpServerRes, error) {
	return Post[aitype.UpdateAgentMcpServerRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/update_agent_mcp_server", header, in)
}

func DeleteAgentMcpServerApi(ctx context.Context, header http.Header, in *aitype.DeleteAgentMcpServerReq) (*aitype.DeleteAgentMcpServerRes, error) {
	return Post[aitype.DeleteAgentMcpServerRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/delete_agent_mcp_server", header, in)
}

func GetAiAssistantApi(ctx context.Context, header http.Header, in *aitype.GetAiAssistantReq) (*aitype.GetAiAssistantRes, error) {
	return Post[aitype.GetAiAssistantRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_ai_assistant", header, in)
}

func SaveAiAssistantApi(ctx context.Context, header http.Header, in *aitype.SaveAiAssistantReq) (*aitype.SaveAiAssistantRes, error) {
	return Post[aitype.SaveAiAssistantRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/save_ai_assistant", header, in)
}

func GetLatestWorkspaceApi(ctx context.Context, header http.Header, in *aitype.GetLatestWorkspaceReq) (*aitype.GetLatestWorkspaceRes, error) {
	return Post[aitype.GetLatestWorkspaceRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/get_latest_workspace", header, in)
}

func SaveWorkspacePathApi(ctx context.Context, header http.Header, in *aitype.SaveWorkspacePathReq) (*aitype.SaveWorkspacePathRes, error) {
	return Post[aitype.SaveWorkspacePathRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/save_workspace_path", header, in)
}

func UpsertWorkspaceApi(ctx context.Context, header http.Header, in *aitype.UpsertWorkspaceReq) (*aitype.UpsertWorkspaceRes, error) {
	return Post[aitype.UpsertWorkspaceRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/upsert_workspace", header, in)
}

func ListWorkspacesByUserApi(ctx context.Context, header http.Header, in *aitype.ListWorkspacesByUserReq) (*aitype.ListWorkspacesByUserRes, error) {
	return Post[aitype.ListWorkspacesByUserRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiconfig/v1/list_workspaces_by_user", header, in)
}

func CreateCollectionApi(ctx context.Context, header http.Header, in *aitype.CreateCollectionReq) (*aitype.CreateCollectionRes, error) {
	return Post[aitype.CreateCollectionRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/create_collection", header, in)
}

func UpdateCollectionApi(ctx context.Context, header http.Header, in *aitype.UpdateCollectionReq) (*aitype.UpdateCollectionRes, error) {
	return Post[aitype.UpdateCollectionRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/update_collection", header, in)
}

func DeleteCollectionApi(ctx context.Context, header http.Header, in *aitype.DeleteCollectionReq) (*aitype.DeleteCollectionRes, error) {
	return Post[aitype.DeleteCollectionRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/delete_collection", header, in)
}

func GetCollectionApi(ctx context.Context, header http.Header, in *aitype.GetCollectionReq) (*aitype.GetCollectionRes, error) {
	return Post[aitype.GetCollectionRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/get_collection", header, in)
}

func ListCollectionsApi(ctx context.Context, header http.Header, in *aitype.ListCollectionsReq) (*aitype.ListCollectionsRes, error) {
	return Post[aitype.ListCollectionsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/list_collections", header, in)
}

func CreateDocumentApi(ctx context.Context, header http.Header, in *aitype.CreateDocumentReq) (*aitype.CreateDocumentRes, error) {
	return Post[aitype.CreateDocumentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/create_document", header, in)
}

func UpdateDocumentApi(ctx context.Context, header http.Header, in *aitype.UpdateDocumentReq) (*aitype.UpdateDocumentRes, error) {
	return Post[aitype.UpdateDocumentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/update_document", header, in)
}

func DeleteDocumentApi(ctx context.Context, header http.Header, in *aitype.DeleteDocumentReq) (*aitype.DeleteDocumentRes, error) {
	return Post[aitype.DeleteDocumentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/delete_document", header, in)
}

func GetDocumentApi(ctx context.Context, header http.Header, in *aitype.GetDocumentReq) (*aitype.GetDocumentRes, error) {
	return Post[aitype.GetDocumentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/get_document", header, in)
}

func ListDocumentsApi(ctx context.Context, header http.Header, in *aitype.ListDocumentsReq) (*aitype.ListDocumentsRes, error) {
	return Post[aitype.ListDocumentsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/list_documents", header, in)
}

func ReindexDocumentApi(ctx context.Context, header http.Header, in *aitype.ReindexDocumentReq) (*aitype.ReindexDocumentRes, error) {
	return Post[aitype.ReindexDocumentRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/reindex_document", header, in)
}

func SearchKnowledgeApi(ctx context.Context, header http.Header, in *aitype.SearchKnowledgeReq) (*aitype.SearchKnowledgeRes, error) {
	return Post[aitype.SearchKnowledgeRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/search_knowledge", header, in)
}

func RetrieveCollectionApi(ctx context.Context, header http.Header, in *aitype.RetrieveCollectionReq) (*aitype.RetrieveCollectionRes, error) {
	return Post[aitype.RetrieveCollectionRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/aiknowledge/v1/retrieve_collection", header, in)
}
