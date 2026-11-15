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

type DeleteDigitalMcpLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 删除 MCP 服务
func NewDeleteDigitalMcpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDigitalMcpLogic {
	return &DeleteDigitalMcpLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("DeleteDigitalMcp", ctx),
	}
}

func (l *DeleteDigitalMcpLogic) DeleteDigitalMcp(req *types.DeleteDigitalMcpReq) (resp *types.DeleteDigitalMcpRes, err error) {
	// todo: add your logic here and delete this line

	return
}
