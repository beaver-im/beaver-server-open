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

type InternalUpdateDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 更新数字伙伴
func NewInternalUpdateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalUpdateDigitalLogic {
	return &InternalUpdateDigitalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalUpdateDigital", ctx),
	}
}

func (l *InternalUpdateDigitalLogic) InternalUpdateDigital(req *types.InternalUpdateDigitalReq) (resp *types.InternalUpdateDigitalRes, err error) {
	// todo: add your logic here and delete this line

	return
}
