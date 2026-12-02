/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package digital

import (
	"context"
	"errors"

	agent "github.com/beaver-im/beaver-server-open/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"
)

type DeleteDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewDeleteDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDigitalKnowledgeSourceDocLogic {
	return &DeleteDigitalKnowledgeSourceDocLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("delete_digital_knowledge_source_doc", ctx)}
}

// DeleteDigitalKnowledgeSourceDoc 只删知识源集合里的一条在线文档引用（软删 + 清索引），
// 不动 doc 域的在线文档本体。鉴权与归属仍按知识源行校验，避免越权删别人的引用。
func (l *DeleteDigitalKnowledgeSourceDocLogic) DeleteDigitalKnowledgeSourceDoc(req *types.DeleteDigitalKnowledgeSourceDocReq) (resp *types.DeleteDigitalKnowledgeSourceDocRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	if req.DocumentID == "" {
		return nil, errors.New("documentId 不能为空")
	}
	if _, err := loadOwnedKnowledgeSource(l.svcCtx.DB, req.UserID, req.DigitalID, req.KnowledgeSourceID); err != nil {
		return nil, err
	}
	if _, rpcErr := agent.DeleteDocumentApi(l.ctx, nil, &agenttype.DeleteDocumentReq{
		DocumentId: req.DocumentID,
	}); rpcErr != nil {
		l.logger.Error(model.LogMsg{Text: "删除知识源在线文档引用失败", Data: map[string]interface{}{"documentId": req.DocumentID, "err": rpcErr.Error()}})
		return nil, errors.New("删除文档引用失败")
	}
	return &types.DeleteDigitalKnowledgeSourceDocRes{}, nil
}
