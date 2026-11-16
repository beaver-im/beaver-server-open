/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package domain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	user_models "github.com/beaver-im/beaver-server-open/pkg/app/account/account_models/user"
	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog/model"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func CreateDigital(ctx context.Context, db *gorm.DB, in *CreateDigitalReq) (*CreateDigitalRes, error) {
	logger := beaverlog.New("CreateDigitalLogic", ctx)
	if in.Name == "" || in.OwnerId == "" {
		return nil, errors.New("名称和创建者不能为空")
	}
	if in.Runtime != digitalmodels.DigitalRuntimeBuiltin &&
		in.Runtime != digitalmodels.DigitalRuntimeExternal &&
		in.Runtime != digitalmodels.DigitalRuntimeWorkflow {
		return nil, errors.New("runtime 无效")
	}
	// builtin/workflow 必须绑 Agent;external 可不绑(外部自己跑大脑)。
	if in.Runtime != digitalmodels.DigitalRuntimeExternal && in.AgentId == "" {
		return nil, errors.New("builtin/workflow 模式必须绑定 agentId")
	}
	if in.Source != digitalmodels.DigitalSourceSystem && in.Source != digitalmodels.DigitalSourceOpen {
		return nil, errors.New("source 无效")
	}
	visibility := in.Visibility
	if visibility == "" {
		visibility = digitalmodels.DigitalVisibilityPrivate
	}
	if visibility != digitalmodels.DigitalVisibilityPrivate &&
		visibility != digitalmodels.DigitalVisibilityPartial &&
		visibility != digitalmodels.DigitalVisibilityPublic {
		return nil, errors.New("visibility 无效")
	}

	createRes, err := server.UserCreate(ctx, nil, &servertype.UserCreateReq{
		NickName: in.Name,
		Abstract: in.Description,
		UserType: int32(user_models.UserTypeDigital),
		Source:   int32(user_models.SourceGroup),
	})
	if err != nil {
		return nil, errors.New("创建数字伙伴 IM 用户失败")
	}
	if in.Avatar != "" {
		_, _ = server.UserUpdateDisplay(ctx, nil, &servertype.UserUpdateDisplayReq{
			UserId: createRes.UserID,
			Avatar: in.Avatar,
		})
	}

	// 渠道身份只存 agent_id 引用,不复制任何编排字段。
	partner := digitalmodels.OpenDigital{
		DigitalID:  createRes.UserID,
		OwnerID:    in.OwnerId,
		AgentID:    in.AgentId,
		Runtime:    in.Runtime,
		Visibility: visibility,
		Source:     in.Source,
		Status:     digitalmodels.DigitalStatusEnabled,
		Version:    1,
	}
	res := &CreateDigitalRes{DigitalId: partner.DigitalID}
	if in.Runtime == digitalmodels.DigitalRuntimeExternal {
		digitalKey, digitalSecret := newExternalCredentials()
		partner.DigitalKey = digitalKey
		partner.DigitalSecret = digitalSecret
		res.DigitalKey = digitalKey
		res.DigitalSecret = digitalSecret
	}
	if err := db.Create(&partner).Error; err != nil {
		return nil, errors.New("创建数字伙伴失败")
	}
	// 大脑配置已迁到 AI 服务 agents 表,open 侧只存 agent_id 引用。
	logger.Info(model.LogMsg{Text: "数字伙伴已创建", Data: map[string]any{"digitalId": partner.DigitalID, "agentId": in.AgentId}})
	return res, nil
}

func GetDigitalByUserID(ctx context.Context, db *gorm.DB, in *GetDigitalByUserIDReq) (*GetDigitalByUserIDRes, error) {
	if in.DigitalUserId == "" {
		return &GetDigitalByUserIDRes{Found: false}, nil
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where("digital_id = ?", in.DigitalUserId).First(&partner).Error; err != nil {
		return &GetDigitalByUserIDRes{Found: false}, nil
	}
	return &GetDigitalByUserIDRes{
		Found:         true,
		DigitalKey:    partner.DigitalKey,
		DigitalUserId: partner.DigitalID,
		Runtime:       partner.Runtime,
	}, nil
}

// GetDigitalConfig agent 运行时来取:只返回 agent_id(去 AI 服务 GetAgent 取大脑) + 渠道参数。
func GetDigitalConfig(ctx context.Context, db *gorm.DB, in *GetDigitalConfigReq) (*GetDigitalConfigRes, error) {
	if in.DigitalId == "" {
		return nil, errors.New("digital_id 不能为空")
	}
	var digital digitalmodels.OpenDigital
	if err := db.Where("digital_id = ?", in.DigitalId).First(&digital).Error; err != nil {
		return nil, errors.New("数字伙伴不存在")
	}
	res := &GetDigitalConfigRes{
		DigitalId: in.DigitalId,
		Runtime:   digital.Runtime,
		AgentId:   digital.AgentID,
	}
	// 渠道参数(非大脑),仅 external 用得上。
	var ch digitalmodels.OpenDigitalChannelConfig
	if err := db.Where("digital_id = ?", in.DigitalId).First(&ch).Error; err == nil && ch.ExternalConfig != nil {
		if b, err := json.Marshal(ch.ExternalConfig); err == nil {
			res.ExternalConfig = string(b)
		}
	}
	return res, nil
}

func ListDigitals(ctx context.Context, db *gorm.DB, in *ListDigitalsReq) (*ListDigitalsRes, error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query := db.Model(&digitalmodels.OpenDigital{})
	if in.Source != "" {
		query = query.Where("source = ?", in.Source)
	}
	if in.Status >= 0 {
		query = query.Where("status = ?", in.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []digitalmodels.OpenDigital
	if err := query.Order("id desc").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.DigitalID)
	}
	names := map[string]*servertype.UserInfo{}
	if len(ids) > 0 {
		if res, err := server.UserListInfo(ctx, nil, &servertype.UserListInfoReq{UserIdList: ids}); err == nil && res != nil {
			names = res.UserInfo
		}
	}

	list := make([]DigitalItem, 0, len(rows))
	for _, row := range rows {
		item := DigitalItem{
			DigitalId:  row.DigitalID,
			OwnerId:    row.OwnerID,
			AgentId:    row.AgentID,
			Runtime:    row.Runtime,
			Visibility: row.Visibility,
			Status:     int32(row.Status),
			Source:     row.Source,
			CreatedAt:  row.CreatedAt.Unix(),
		}
		if u, ok := names[row.DigitalID]; ok && u != nil {
			item.Name = u.NickName
			item.Description = u.Abstract
			item.Avatar = u.Avatar
		}
		list = append(list, item)
	}
	return &ListDigitalsRes{Total: total, List: list}, nil
}

func UpdateDigital(ctx context.Context, db *gorm.DB, in *UpdateDigitalReq) (*UpdateDigitalRes, error) {
	if in.DigitalId == "" {
		return nil, errors.New("digitalId 不能为空")
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where("digital_id = ?", in.DigitalId).First(&partner).Error; err != nil {
		return nil, errors.New("数字伙伴不存在")
	}
	if in.Status != 0 && in.Status != int32(digitalmodels.DigitalStatusEnabled) && in.Status != int32(digitalmodels.DigitalStatusDisabled) {
		return nil, errors.New("status 无效")
	}
	if in.Visibility != "" &&
		in.Visibility != digitalmodels.DigitalVisibilityPrivate &&
		in.Visibility != digitalmodels.DigitalVisibilityPartial &&
		in.Visibility != digitalmodels.DigitalVisibilityPublic {
		return nil, errors.New("visibility 无效")
	}
	if in.AgentId != "" && partner.Runtime == digitalmodels.DigitalRuntimeExternal {
		return nil, errors.New("external 模式不绑 Agent")
	}

	if in.Name != "" {
		if _, err := server.UserUpdateDisplay(ctx, nil, &servertype.UserUpdateDisplayReq{
			UserId:   in.DigitalId,
			NickName: in.Name,
		}); err != nil {
			return nil, errors.New("更新名称失败")
		}
	}
	updates := map[string]any{"version": gorm.Expr("version + 1")}
	if in.Status != 0 {
		updates["status"] = in.Status
	}
	if in.Visibility != "" {
		updates["visibility"] = in.Visibility
	}
	if in.AgentId != "" {
		updates["agent_id"] = in.AgentId
	}
	if err := db.Model(&partner).Updates(updates).Error; err != nil {
		return nil, errors.New("更新数字伙伴失败")
	}
	return &UpdateDigitalRes{}, nil
}

func newExternalCredentials() (digitalKey, digitalSecret string) {
	digitalKey = fmt.Sprintf("dig_%s", uuid.New().String()[:8])
	digitalSecret = uuid.New().String() + uuid.New().String()
	return digitalKey, digitalSecret
}
