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

type InternalListDigitalsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 数字伙伴列表
func NewInternalListDigitalsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InternalListDigitalsLogic {
	return &InternalListDigitalsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("InternalListDigitals", ctx),
	}
}

func (l *InternalListDigitalsLogic) InternalListDigitals(req *types.InternalListDigitalsReq) (resp *types.InternalListDigitalsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
