package portal_bot

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type SetBotAdminsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 设置机器人管理员
func NewSetBotAdminsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetBotAdminsLogic {
	return &SetBotAdminsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetBotAdmins", ctx),
	}
}

func (l *SetBotAdminsLogic) SetBotAdmins(req *types.SetBotAdminsReq) (resp *types.SetBotAdminsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
