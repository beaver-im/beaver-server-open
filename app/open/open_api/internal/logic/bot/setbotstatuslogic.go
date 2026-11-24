package bot

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type SetBotStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 发布 / 取消发布
func NewSetBotStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetBotStatusLogic {
	return &SetBotStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetBotStatus", ctx),
	}
}

func (l *SetBotStatusLogic) SetBotStatus(req *types.SetBotStatusReq) (resp *types.SetBotStatusRes, err error) {
	// todo: add your logic here and delete this line

	return
}
