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

type InternalUpdateBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 更新机器人
func NewInternalUpdateBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalUpdateBotLogic {
	return &InternalUpdateBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalUpdateBot", ctx),
	}
}

func (l *InternalUpdateBotLogic) InternalUpdateBot(req *types.InternalUpdateBotReq) (resp *types.InternalUpdateBotRes, err error) {
	// todo: add your logic here and delete this line

	return
}
