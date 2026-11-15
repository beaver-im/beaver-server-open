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

type CheckDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 检查在线文档链接：解析 + 鉴权，只校验不建引用
func NewCheckDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckDigitalKnowledgeSourceDocLogic {
	return &CheckDigitalKnowledgeSourceDocLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CheckDigitalKnowledgeSourceDoc", ctx),
	}
}

func (l *CheckDigitalKnowledgeSourceDocLogic) CheckDigitalKnowledgeSourceDoc(req *types.CheckDigitalKnowledgeSourceDocReq) (resp *types.CheckDigitalKnowledgeSourceDocRes, err error) {
	// todo: add your logic here and delete this line

	return
}
