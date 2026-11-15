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

package handler

import (
	"encoding/json"
	"net/http"

	"beaver/common/response"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/types/open_rpc"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterS2SHandlers 把内部编排面的业务端点挂上 S2S Bearer 验签中间件。
//
// A 主体核心服务与 beaver-backend 经 client_credentials 换票后带 Bearer 调用；
// 端点零转换透传本仓 open_rpc gRPC（入参/出参均为 proto 类型），机器对机器。
// 端点集合与 beaver-server/remote/open、beaver-backend/remote/open 一一对应。
func RegisterS2SHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{ctx.InternalToken},
			[]rest.Route{
				{Method: http.MethodPost, Path: "/internal/Open.ExchangeToken", Handler: OpenExchangeTokenHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.GetDigitalByUserID", Handler: OpenGetDigitalByUserIDHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.GetDigitalConfig", Handler: OpenGetDigitalConfigHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.ListBots", Handler: OpenListBotsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.UpdateBot", Handler: OpenUpdateBotHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.ListDigitals", Handler: OpenListDigitalsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.CreateDigital", Handler: OpenCreateDigitalHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.UpdateDigital", Handler: OpenUpdateDigitalHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.ListOpenOAuth", Handler: OpenListOpenOAuthHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Open.UpdateOpenOAuth", Handler: OpenUpdateOpenOAuthHandler(ctx)},
			}...,
		),
	)
}

func OpenExchangeTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.ExchangeTokenReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.ExchangeToken(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenGetDigitalByUserIDHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.GetDigitalByUserIDReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.GetDigitalByUserID(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenGetDigitalConfigHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.GetDigitalConfigReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.GetDigitalConfig(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenListBotsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.ListBotsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.ListBots(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenUpdateBotHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.UpdateBotReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.UpdateBot(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenListDigitalsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.ListDigitalsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.ListDigitals(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenCreateDigitalHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.CreateDigitalReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.CreateDigital(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenUpdateDigitalHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.UpdateDigitalReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.UpdateDigital(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenListOpenOAuthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.ListOpenOAuthReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.ListOpenOAuth(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}

func OpenUpdateOpenOAuthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req open_rpc.UpdateOpenOAuthReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		resp, err := svcCtx.OpenRpc.UpdateOpenOAuth(r.Context(), &req)
		response.Response(r, w, resp, err)
	}
}
