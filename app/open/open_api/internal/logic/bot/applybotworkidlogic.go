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

type ApplyBotWorkIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 申请工号（创建 IM 用户，幂等）
func NewApplyBotWorkIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyBotWorkIdLogic {
	return &ApplyBotWorkIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ApplyBotWorkId", ctx),
	}
}

func (l *ApplyBotWorkIdLogic) ApplyBotWorkId(req *types.ApplyBotWorkIdReq) (resp *types.ApplyBotWorkIdRes, err error) {
	// todo: add your logic here and delete this line

	return
}
