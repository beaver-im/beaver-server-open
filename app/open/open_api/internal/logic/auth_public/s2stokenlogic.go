package auth_public

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type S2STokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 内部服务换票（clientId + clientSecret 换 S2S Bearer）
func NewS2STokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *S2STokenLogic {
	return &S2STokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("S2SToken", ctx),
	}
}

func (l *S2STokenLogic) S2SToken(req *types.S2STokenReq) (resp *types.S2STokenRes, err error) {
	// todo: add your logic here and delete this line

	return
}
