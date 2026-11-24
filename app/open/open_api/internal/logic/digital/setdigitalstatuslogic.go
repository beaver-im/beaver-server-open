package digital

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type SetDigitalStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 发布 / 取消发布数字伙伴
func NewSetDigitalStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetDigitalStatusLogic {
	return &SetDigitalStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetDigitalStatus", ctx),
	}
}

func (l *SetDigitalStatusLogic) SetDigitalStatus(req *types.SetDigitalStatusReq) (resp *types.SetDigitalStatusRes, err error) {
	// todo: add your logic here and delete this line

	return
}
