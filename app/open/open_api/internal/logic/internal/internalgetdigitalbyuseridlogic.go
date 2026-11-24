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

type InternalGetDigitalByUserIDLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 按数字伙伴用户 ID 查询 Digital
func NewInternalGetDigitalByUserIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalGetDigitalByUserIDLogic {
	return &InternalGetDigitalByUserIDLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalGetDigitalByUserID", ctx),
	}
}

func (l *InternalGetDigitalByUserIDLogic) InternalGetDigitalByUserID(req *types.InternalGetDigitalByUserIDReq) (resp *types.InternalGetDigitalByUserIDRes, err error) {
	// todo: add your logic here and delete this line

	return
}
