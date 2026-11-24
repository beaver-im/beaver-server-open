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

type InternalListOpenOAuthLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// OAuth 应用列表
func NewInternalListOpenOAuthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalListOpenOAuthLogic {
	return &InternalListOpenOAuthLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalListOpenOAuth", ctx),
	}
}

func (l *InternalListOpenOAuthLogic) InternalListOpenOAuth(req *types.InternalListOpenOAuthReq) (resp *types.InternalListOpenOAuthRes, err error) {
	// todo: add your logic here and delete this line

	return
}
