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

type GetDigitalInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取 Digital 自身信息
func NewGetDigitalInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDigitalInfoLogic {
	return &GetDigitalInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetDigitalInfo", ctx),
	}
}

func (l *GetDigitalInfoLogic) GetDigitalInfo(req *types.GetDigitalInfoReq) (resp *types.GetDigitalInfoRes, err error) {
	// todo: add your logic here and delete this line

	return
}
