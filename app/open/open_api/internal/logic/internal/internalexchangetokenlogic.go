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

type InternalExchangeTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 用授权码换取用户 Token
func NewInternalExchangeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalExchangeTokenLogic {
	return &InternalExchangeTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalExchangeToken", ctx),
	}
}

func (l *InternalExchangeTokenLogic) InternalExchangeToken(req *types.InternalExchangeTokenReq) (resp *types.InternalExchangeTokenRes, err error) {
	// todo: add your logic here and delete this line

	return
}
