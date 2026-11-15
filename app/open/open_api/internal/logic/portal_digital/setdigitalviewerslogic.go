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

type SetDigitalViewersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 设置数字伙伴可见用户（partial）
func NewSetDigitalViewersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetDigitalViewersLogic {
	return &SetDigitalViewersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetDigitalViewers", ctx),
	}
}

func (l *SetDigitalViewersLogic) SetDigitalViewers(req *types.SetDigitalViewersReq) (resp *types.SetDigitalViewersRes, err error) {
	// todo: add your logic here and delete this line

	return
}
