package portal_bot

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type ListBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器人列表
func NewListBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBotLogic {
	return &ListBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ListBot", ctx),
	}
}

func (l *ListBotLogic) ListBot(req *types.ListBotReq) (resp *types.ListBotRes, err error) {
	// todo: add your logic here and delete this line

	return
}
