package ws_public

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type OpenWsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 建立长连接（WebSocket 升级）
func NewOpenWsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenWsLogic {
	return &OpenWsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("OpenWs", ctx),
	}
}

func (l *OpenWsLogic) OpenWs(req *types.OpenWsReq) (resp *types.OpenWsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
