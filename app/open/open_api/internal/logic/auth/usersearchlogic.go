/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package auth

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type UserSearchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// Portal 用户搜索（MemberPicker）
func NewUserSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserSearchLogic {
	return &UserSearchLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("UserSearch", ctx),
	}
}

func (l *UserSearchLogic) UserSearch(req *types.UserSearchReq) (resp *types.UserSearchRes, err error) {
	// type 与前端一致：userId / email（account_rpc 也支持 phone）。
	searchType := req.Type
	if searchType == "" {
		searchType = "email"
	}

	res, err := server.SearchUserApi(l.ctx, nil, &servertype.SearchUserReq{
		Keyword: req.Keyword,
		Type:    searchType,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "Portal 搜索用户失败", Data: map[string]interface{}{"keyword": req.Keyword, "type": searchType, "err": err.Error()}})
		return nil, err
	}
	if res == nil || res.UserInfo == nil {
		// 未找到用户：返回空对象，前端按空结果提示。
		return &types.UserSearchRes{}, nil
	}

	u := res.UserInfo
	return &types.UserSearchRes{
		UserId:   u.UserID,
		NickName: u.NickName,
		Avatar:   u.Avatar,
		Email:    u.Email,
		Abstract: u.Abstract,
	}, nil
}
