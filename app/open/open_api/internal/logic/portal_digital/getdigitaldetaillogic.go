package portal_digital

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type GetDigitalDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 数字伙伴详情
func NewGetDigitalDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDigitalDetailLogic {
	return &GetDigitalDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetDigitalDetail", ctx),
	}
}

func (l *GetDigitalDetailLogic) GetDigitalDetail(req *types.GetDigitalDetailReq) (resp *types.GetDigitalDetailRes, err error) {
	// todo: add your logic here and delete this line

	return
}
