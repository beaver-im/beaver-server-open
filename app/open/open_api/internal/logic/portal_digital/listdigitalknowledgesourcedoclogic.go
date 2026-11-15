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

type ListDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 知识源文档列表
func NewListDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDigitalKnowledgeSourceDocLogic {
	return &ListDigitalKnowledgeSourceDocLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ListDigitalKnowledgeSourceDoc", ctx),
	}
}

func (l *ListDigitalKnowledgeSourceDocLogic) ListDigitalKnowledgeSourceDoc(req *types.ListDigitalKnowledgeSourceDocReq) (resp *types.ListDigitalKnowledgeSourceDocRes, err error) {
	// todo: add your logic here and delete this line

	return
}
