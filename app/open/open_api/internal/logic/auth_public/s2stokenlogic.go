package auth_public

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	s2s "github.com/beaver-im/beaver-server-open/utils/s2s"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

type S2STokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 内部服务换票（clientId + clientSecret 换 S2S Bearer）
func NewS2STokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *S2STokenLogic {
	return &S2STokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("S2SToken", ctx),
	}
}

// S2SToken 只签发服务票：clientId + clientSecret 走 S2S.Clients 注册表。
// 票据 styp=service、sub=clientId，与数字伙伴票同一种 JWT、同一受众（open:api），下游统一验签取身份。
// 数字伙伴（open_digital 表里的凭据）走 GetToken，两个端点不复用，避免主体串味。
func (l *S2STokenLogic) S2SToken(req *types.S2STokenReq) (resp *types.S2STokenRes, err error) {
	scopes, ok := s2s.AuthenticateClient(l.svcCtx.Config.S2S.Clients, req.ClientID, req.ClientSecret)
	if !ok {
		return nil, errors.New("invalid_client")
	}

	ttl := s2s.TokenTTL
	signed, err := s2s.IssueToken(s2s.IssueArgs{
		Secret:      l.svcCtx.Config.S2S.Secret,
		Issuer:      l.svcCtx.Config.Name,
		ClientID:    req.ClientID,
		SubjectType: s2s.SubjectTypeService,
		SubjectID:   req.ClientID,
		Audience:    s2s.AudienceOpen,
		Scopes:      scopes,
		TTL:         ttl,
	})
	if err != nil {
		return nil, err
	}

	return &types.S2STokenRes{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(ttl.Seconds()),
	}, nil
}
