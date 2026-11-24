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

type AddDigitalToGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 将 Digital 加入群
func NewAddDigitalToGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddDigitalToGroupLogic {
	return &AddDigitalToGroupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("AddDigitalToGroup", ctx),
	}
}

func (l *AddDigitalToGroupLogic) AddDigitalToGroup(req *types.AddDigitalToGroupReq) (resp *types.AddDigitalToGroupRes, err error) {
	// todo: add your logic here and delete this line

	return
}
