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

type DeleteDigitalKnowledgeSourceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 删除知识源
func NewDeleteDigitalKnowledgeSourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDigitalKnowledgeSourceLogic {
	return &DeleteDigitalKnowledgeSourceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("DeleteDigitalKnowledgeSource", ctx),
	}
}

func (l *DeleteDigitalKnowledgeSourceLogic) DeleteDigitalKnowledgeSource(req *types.DeleteDigitalKnowledgeSourceReq) (resp *types.DeleteDigitalKnowledgeSourceRes, err error) {
	// todo: add your logic here and delete this line

	return
}
