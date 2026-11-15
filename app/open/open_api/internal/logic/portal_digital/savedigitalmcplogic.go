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

type SaveDigitalMcpLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 新建/更新 MCP 服务
func NewSaveDigitalMcpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDigitalMcpLogic {
	return &SaveDigitalMcpLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SaveDigitalMcp", ctx),
	}
}

func (l *SaveDigitalMcpLogic) SaveDigitalMcp(req *types.SaveDigitalMcpReq) (resp *types.SaveDigitalMcpRes, err error) {
	// todo: add your logic here and delete this line

	return
}
