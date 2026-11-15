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

type SetDigitalAdminsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 设置数字伙伴管理员
func NewSetDigitalAdminsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetDigitalAdminsLogic {
	return &SetDigitalAdminsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetDigitalAdmins", ctx),
	}
}

func (l *SetDigitalAdminsLogic) SetDigitalAdmins(req *types.SetDigitalAdminsReq) (resp *types.SetDigitalAdminsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
