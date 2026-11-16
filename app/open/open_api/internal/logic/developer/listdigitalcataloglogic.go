/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package developer

import (
	"context"
	"errors"

	ai "github.com/beaver-im/beaver-server-open/remote/ai"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	aitype "github.com/beaver-im/beaver-server-open/types/remote/ai"
)

type ListDigitalCatalogLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListDigitalCatalogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDigitalCatalogLogic {
	return &ListDigitalCatalogLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("list_digital_catalog", ctx)}
}

// ListDigitalCatalog 工具广场与 MCP 目录：平台启用中的工具/服务。
// 数字伙伴只存 ID 引用，名称与描述从这里取，避免在 open 库里复制一份。
func (l *ListDigitalCatalogLogic) ListDigitalCatalog(_ *types.ListDigitalCatalogReq) (resp *types.ListDigitalCatalogRes, err error) {
	toolRes, err := ai.ListAgentTools(l.ctx, nil, &aitype.ListAgentToolsReq{Status: 1})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询工具目录失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("查询工具目录失败")
	}
	mcpRes, err := ai.ListAgentMcpServers(l.ctx, nil, &aitype.ListAgentMcpServersReq{Status: 1})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询 MCP 目录失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("查询 MCP 目录失败")
	}

	tools := make([]types.DigitalToolItem, 0, len(toolRes.Tools))
	for _, item := range toolRes.Tools {
		tools = append(tools, types.DigitalToolItem{
			ToolID:   item.ToolId,
			Name:     item.Name,
			ToolType: item.ToolType,
			Source:   item.Source,
			Status:   int(item.Status),
			Config:   item.Config,
		})
	}
	servers := make([]types.DigitalMcpItem, 0, len(mcpRes.Servers))
	for _, item := range mcpRes.Servers {
		servers = append(servers, types.DigitalMcpItem{
			McpServerID: item.McpServerId,
			Name:        item.Name,
			ServerName:  item.ServerName,
			Transport:   item.Transport,
			Source:      item.Source,
			Status:      int(item.Status),
			Config:      item.Config,
			Tools:       item.Tools,
		})
	}
	return &types.ListDigitalCatalogRes{Tools: tools, McpServers: servers}, nil
}
