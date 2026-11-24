package agent

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type DigitalSendMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// Digital 发送消息到 IM 会话
func NewDigitalSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DigitalSendMessageLogic {
	return &DigitalSendMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("DigitalSendMessage", ctx),
	}
}

func (l *DigitalSendMessageLogic) DigitalSendMessage(req *types.DigitalSendMessageReq) (resp *types.DigitalSendMessageRes, err error) {
	// todo: add your logic here and delete this line

	return
}
