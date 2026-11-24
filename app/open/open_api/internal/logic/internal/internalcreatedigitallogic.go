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

type InternalCreateDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 创建数字伙伴
func NewInternalCreateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalCreateDigitalLogic {
	return &InternalCreateDigitalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalCreateDigital", ctx),
	}
}

func (l *InternalCreateDigitalLogic) InternalCreateDigital(req *types.InternalCreateDigitalReq) (resp *types.InternalCreateDigitalRes, err error) {
	// todo: add your logic here and delete this line

	return
}
