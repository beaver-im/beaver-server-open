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

// AI 服务（beaver-ai）S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /internal/Ai.<Method>，
// 信封 result 解成 types/remote/ai 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package ai

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	aitype "github.com/beaver-im/beaver-server-open/types/remote/ai"
)

func GetAgentApp(ctx context.Context, header http.Header, in *aitype.GetAgentAppReq) (*aitype.GetAgentAppRes, error) {
	return Post[aitype.GetAgentAppRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetAgentApp", header, in)
}

func ListAgentApps(ctx context.Context, header http.Header, in *aitype.ListAgentAppsReq) (*aitype.ListAgentAppsRes, error) {
	return Post[aitype.ListAgentAppsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListAgentApps", header, in)
}

func CreateAgentApp(ctx context.Context, header http.Header, in *aitype.CreateAgentAppReq) (*aitype.CreateAgentAppRes, error) {
	return Post[aitype.CreateAgentAppRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateAgentApp", header, in)
}

func UpdateAgentApp(ctx context.Context, header http.Header, in *aitype.UpdateAgentAppReq) (*aitype.UpdateAgentAppRes, error) {
	return Post[aitype.UpdateAgentAppRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateAgentApp", header, in)
}

func DeleteAgentApp(ctx context.Context, header http.Header, in *aitype.DeleteAgentAppReq) (*aitype.DeleteAgentAppRes, error) {
	return Post[aitype.DeleteAgentAppRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteAgentApp", header, in)
}

func GetAgentModel(ctx context.Context, header http.Header, in *aitype.GetAgentModelReq) (*aitype.GetAgentModelRes, error) {
	return Post[aitype.GetAgentModelRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetAgentModel", header, in)
}

func ListAgentModels(ctx context.Context, header http.Header, in *aitype.ListAgentModelsReq) (*aitype.ListAgentModelsRes, error) {
	return Post[aitype.ListAgentModelsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListAgentModels", header, in)
}

func CreateAgentModel(ctx context.Context, header http.Header, in *aitype.CreateAgentModelReq) (*aitype.CreateAgentModelRes, error) {
	return Post[aitype.CreateAgentModelRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateAgentModel", header, in)
}

func UpdateAgentModel(ctx context.Context, header http.Header, in *aitype.UpdateAgentModelReq) (*aitype.UpdateAgentModelRes, error) {
	return Post[aitype.UpdateAgentModelRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateAgentModel", header, in)
}

func DeleteAgentModel(ctx context.Context, header http.Header, in *aitype.DeleteAgentModelReq) (*aitype.DeleteAgentModelRes, error) {
	return Post[aitype.DeleteAgentModelRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteAgentModel", header, in)
}

func ListAgentCredentials(ctx context.Context, header http.Header, in *aitype.ListAgentCredentialsReq) (*aitype.ListAgentCredentialsRes, error) {
	return Post[aitype.ListAgentCredentialsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListAgentCredentials", header, in)
}

func CreateAgentCredential(ctx context.Context, header http.Header, in *aitype.CreateAgentCredentialReq) (*aitype.CreateAgentCredentialRes, error) {
	return Post[aitype.CreateAgentCredentialRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateAgentCredential", header, in)
}

func UpdateAgentCredential(ctx context.Context, header http.Header, in *aitype.UpdateAgentCredentialReq) (*aitype.UpdateAgentCredentialRes, error) {
	return Post[aitype.UpdateAgentCredentialRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateAgentCredential", header, in)
}

func DeleteAgentCredential(ctx context.Context, header http.Header, in *aitype.DeleteAgentCredentialReq) (*aitype.DeleteAgentCredentialRes, error) {
	return Post[aitype.DeleteAgentCredentialRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteAgentCredential", header, in)
}

func GetAgentTool(ctx context.Context, header http.Header, in *aitype.GetAgentToolReq) (*aitype.GetAgentToolRes, error) {
	return Post[aitype.GetAgentToolRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetAgentTool", header, in)
}

func ListAgentTools(ctx context.Context, header http.Header, in *aitype.ListAgentToolsReq) (*aitype.ListAgentToolsRes, error) {
	return Post[aitype.ListAgentToolsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListAgentTools", header, in)
}

func CreateAgentTool(ctx context.Context, header http.Header, in *aitype.CreateAgentToolReq) (*aitype.CreateAgentToolRes, error) {
	return Post[aitype.CreateAgentToolRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateAgentTool", header, in)
}

func UpdateAgentTool(ctx context.Context, header http.Header, in *aitype.UpdateAgentToolReq) (*aitype.UpdateAgentToolRes, error) {
	return Post[aitype.UpdateAgentToolRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateAgentTool", header, in)
}

func DeleteAgentTool(ctx context.Context, header http.Header, in *aitype.DeleteAgentToolReq) (*aitype.DeleteAgentToolRes, error) {
	return Post[aitype.DeleteAgentToolRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteAgentTool", header, in)
}

func GetAgentMcpServer(ctx context.Context, header http.Header, in *aitype.GetAgentMcpServerReq) (*aitype.GetAgentMcpServerRes, error) {
	return Post[aitype.GetAgentMcpServerRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetAgentMcpServer", header, in)
}

func ListAgentMcpServers(ctx context.Context, header http.Header, in *aitype.ListAgentMcpServersReq) (*aitype.ListAgentMcpServersRes, error) {
	return Post[aitype.ListAgentMcpServersRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListAgentMcpServers", header, in)
}

func CreateAgentMcpServer(ctx context.Context, header http.Header, in *aitype.CreateAgentMcpServerReq) (*aitype.CreateAgentMcpServerRes, error) {
	return Post[aitype.CreateAgentMcpServerRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateAgentMcpServer", header, in)
}

func UpdateAgentMcpServer(ctx context.Context, header http.Header, in *aitype.UpdateAgentMcpServerReq) (*aitype.UpdateAgentMcpServerRes, error) {
	return Post[aitype.UpdateAgentMcpServerRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateAgentMcpServer", header, in)
}

func DeleteAgentMcpServer(ctx context.Context, header http.Header, in *aitype.DeleteAgentMcpServerReq) (*aitype.DeleteAgentMcpServerRes, error) {
	return Post[aitype.DeleteAgentMcpServerRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteAgentMcpServer", header, in)
}

func GetAiAssistant(ctx context.Context, header http.Header, in *aitype.GetAiAssistantReq) (*aitype.GetAiAssistantRes, error) {
	return Post[aitype.GetAiAssistantRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetAiAssistant", header, in)
}

func SaveAiAssistant(ctx context.Context, header http.Header, in *aitype.SaveAiAssistantReq) (*aitype.SaveAiAssistantRes, error) {
	return Post[aitype.SaveAiAssistantRes](ctx, commonconfig.AiUrl+"/internal/Ai.SaveAiAssistant", header, in)
}

func GetLatestWorkspace(ctx context.Context, header http.Header, in *aitype.GetLatestWorkspaceReq) (*aitype.GetLatestWorkspaceRes, error) {
	return Post[aitype.GetLatestWorkspaceRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetLatestWorkspace", header, in)
}

func SaveWorkspacePath(ctx context.Context, header http.Header, in *aitype.SaveWorkspacePathReq) (*aitype.SaveWorkspacePathRes, error) {
	return Post[aitype.SaveWorkspacePathRes](ctx, commonconfig.AiUrl+"/internal/Ai.SaveWorkspacePath", header, in)
}

func UpsertWorkspace(ctx context.Context, header http.Header, in *aitype.UpsertWorkspaceReq) (*aitype.UpsertWorkspaceRes, error) {
	return Post[aitype.UpsertWorkspaceRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpsertWorkspace", header, in)
}

func ListWorkspacesByUser(ctx context.Context, header http.Header, in *aitype.ListWorkspacesByUserReq) (*aitype.ListWorkspacesByUserRes, error) {
	return Post[aitype.ListWorkspacesByUserRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListWorkspacesByUser", header, in)
}

func CreateCollection(ctx context.Context, header http.Header, in *aitype.CreateCollectionReq) (*aitype.CreateCollectionRes, error) {
	return Post[aitype.CreateCollectionRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateCollection", header, in)
}

func UpdateCollection(ctx context.Context, header http.Header, in *aitype.UpdateCollectionReq) (*aitype.UpdateCollectionRes, error) {
	return Post[aitype.UpdateCollectionRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateCollection", header, in)
}

func DeleteCollection(ctx context.Context, header http.Header, in *aitype.DeleteCollectionReq) (*aitype.DeleteCollectionRes, error) {
	return Post[aitype.DeleteCollectionRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteCollection", header, in)
}

func GetCollection(ctx context.Context, header http.Header, in *aitype.GetCollectionReq) (*aitype.GetCollectionRes, error) {
	return Post[aitype.GetCollectionRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetCollection", header, in)
}

func ListCollections(ctx context.Context, header http.Header, in *aitype.ListCollectionsReq) (*aitype.ListCollectionsRes, error) {
	return Post[aitype.ListCollectionsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListCollections", header, in)
}

func CreateDocument(ctx context.Context, header http.Header, in *aitype.CreateDocumentReq) (*aitype.CreateDocumentRes, error) {
	return Post[aitype.CreateDocumentRes](ctx, commonconfig.AiUrl+"/internal/Ai.CreateDocument", header, in)
}

func UpdateDocument(ctx context.Context, header http.Header, in *aitype.UpdateDocumentReq) (*aitype.UpdateDocumentRes, error) {
	return Post[aitype.UpdateDocumentRes](ctx, commonconfig.AiUrl+"/internal/Ai.UpdateDocument", header, in)
}

func DeleteDocument(ctx context.Context, header http.Header, in *aitype.DeleteDocumentReq) (*aitype.DeleteDocumentRes, error) {
	return Post[aitype.DeleteDocumentRes](ctx, commonconfig.AiUrl+"/internal/Ai.DeleteDocument", header, in)
}

func GetDocument(ctx context.Context, header http.Header, in *aitype.GetDocumentReq) (*aitype.GetDocumentRes, error) {
	return Post[aitype.GetDocumentRes](ctx, commonconfig.AiUrl+"/internal/Ai.GetDocument", header, in)
}

func ListDocuments(ctx context.Context, header http.Header, in *aitype.ListDocumentsReq) (*aitype.ListDocumentsRes, error) {
	return Post[aitype.ListDocumentsRes](ctx, commonconfig.AiUrl+"/internal/Ai.ListDocuments", header, in)
}

func ReindexDocument(ctx context.Context, header http.Header, in *aitype.ReindexDocumentReq) (*aitype.ReindexDocumentRes, error) {
	return Post[aitype.ReindexDocumentRes](ctx, commonconfig.AiUrl+"/internal/Ai.ReindexDocument", header, in)
}

func SearchKnowledge(ctx context.Context, header http.Header, in *aitype.SearchKnowledgeReq) (*aitype.SearchKnowledgeRes, error) {
	return Post[aitype.SearchKnowledgeRes](ctx, commonconfig.AiUrl+"/internal/Ai.SearchKnowledge", header, in)
}

func RetrieveCollection(ctx context.Context, header http.Header, in *aitype.RetrieveCollectionReq) (*aitype.RetrieveCollectionRes, error) {
	return Post[aitype.RetrieveCollectionRes](ctx, commonconfig.AiUrl+"/internal/Ai.RetrieveCollection", header, in)
}
