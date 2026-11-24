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

type InternalListBotsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器人列表
func NewInternalListBotsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalListBotsLogic {
	return &InternalListBotsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalListBots", ctx),
	}
}

func (l *InternalListBotsLogic) InternalListBots(req *types.InternalListBotsReq) (resp *types.InternalListBotsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
