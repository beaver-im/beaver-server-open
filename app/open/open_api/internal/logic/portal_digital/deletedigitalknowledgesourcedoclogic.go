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

type DeleteDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 删除知识源里的在线文档引用
func NewDeleteDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDigitalKnowledgeSourceDocLogic {
	return &DeleteDigitalKnowledgeSourceDocLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("DeleteDigitalKnowledgeSourceDoc", ctx),
	}
}

func (l *DeleteDigitalKnowledgeSourceDocLogic) DeleteDigitalKnowledgeSourceDoc(req *types.DeleteDigitalKnowledgeSourceDocReq) (resp *types.DeleteDigitalKnowledgeSourceDocRes, err error) {
	// todo: add your logic here and delete this line

	return
}
