package digital

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/utils"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"github.com/beaver-im/beaver-server-open/utils/s2s"
)

// resolveVerifiedDigital 从 JwtS2s 验签后的票据解析调用的数字伙伴。
//
// open 域只有一种 JWT：服务票 styp=service、数字伙伴票 styp=digital。
// 这里只接受 digital，sub 即 DigitalID；服务票调数字伙伴接口一律拒绝，防止越权。
// 发布状态每次回查 DB（票据签发后可能被停用），保证停用即时生效。
func resolveVerifiedDigital(ctx context.Context, svcCtx *svc.ServiceContext) (*digitalmodels.OpenDigital, error) {
	v := s2s.VerifiedFromContext(ctx)
	if v == nil || v.SubjectType != s2s.SubjectTypeDigital || v.SubjectID == "" {
		return nil, errors.New("需要数字伙伴访问令牌")
	}
	partner, err := utils.LoadDigitalByDigitalID(svcCtx.DB, v.SubjectID)
	if err != nil {
		return nil, err
	}
	if err := utils.RequireDigitalEnabled(partner); err != nil {
		return nil, err
	}
	return partner, nil
}
