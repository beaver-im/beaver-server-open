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

type RetrieveDigitalKnowledgeSourceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 知识源召回测试
func NewRetrieveDigitalKnowledgeSourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetrieveDigitalKnowledgeSourceLogic {
	return &RetrieveDigitalKnowledgeSourceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("RetrieveDigitalKnowledgeSource", ctx),
	}
}

func (l *RetrieveDigitalKnowledgeSourceLogic) RetrieveDigitalKnowledgeSource(req *types.RetrieveDigitalKnowledgeSourceReq) (resp *types.RetrieveDigitalKnowledgeSourceRes, err error) {
	// todo: add your logic here and delete this line

	return
}
