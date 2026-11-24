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

type InternalGetDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 查询数字伙伴编排配置
func NewInternalGetDigitalConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalGetDigitalConfigLogic {
	return &InternalGetDigitalConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalGetDigitalConfig", ctx),
	}
}

func (l *InternalGetDigitalConfigLogic) InternalGetDigitalConfig(req *types.InternalGetDigitalConfigReq) (resp *types.InternalGetDigitalConfigRes, err error) {
	// todo: add your logic here and delete this line

	return
}
