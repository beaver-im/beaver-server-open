package internal

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type InternalUpdateOpenOAuthLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 批量更新 OAuth 应用状态
func NewInternalUpdateOpenOAuthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalUpdateOpenOAuthLogic {
	return &InternalUpdateOpenOAuthLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalUpdateOpenOAuth", ctx),
	}
}

func (l *InternalUpdateOpenOAuthLogic) InternalUpdateOpenOAuth(req *types.InternalUpdateOpenOAuthReq) (resp *types.InternalUpdateOpenOAuthRes, err error) {
	// todo: add your logic here and delete this line

	return
}
