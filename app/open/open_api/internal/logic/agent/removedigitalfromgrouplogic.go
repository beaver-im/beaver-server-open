package agent

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type RemoveDigitalFromGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 将 Digital 从群移除
func NewRemoveDigitalFromGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveDigitalFromGroupLogic {
	return &RemoveDigitalFromGroupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("RemoveDigitalFromGroup", ctx),
	}
}

func (l *RemoveDigitalFromGroupLogic) RemoveDigitalFromGroup(req *types.RemoveDigitalFromGroupReq) (resp *types.RemoveDigitalFromGroupRes, err error) {
	// todo: add your logic here and delete this line

	return
}
