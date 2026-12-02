/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package domain

import (
	"github.com/beaver-im/beaver-server-open/remote/account"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"github.com/beaver-im/beaver-server-open/remote/agent"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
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
	// builtin/workflow 的「大脑」是 AI 服务 agents 表里的 Agent。未显式指定 agentId 时
	// 自动建一个并绑定，避免保存编排时因没有 agentId 死锁；external 大脑在外部，不建。
	agentID := in.AgentId
	if in.Runtime != digitalmodels.DigitalRuntimeExternal && agentID == "" {
		agentRes, err := agent.CreateAgentApi(ctx, nil, &agenttype.CreateAgentReq{
			Name:        in.Name,
			Description: in.Description,
			OwnerUserId: in.OwnerId,
			Source:      agenttype.AgentSourceCustom, // AI 侧 source 是 official|custom，非 OpenDigital 的 system|open
			Status:      agenttype.AgentStatusDisabled, // 创建时大脑不可用，发布才启用
		})
		if err != nil {
			return nil, errors.New("创建数字伙伴大脑失败")
		}
		if agentRes == nil || agentRes.AgentID == "" {
			return nil, errors.New("创建数字伙伴大脑失败：未返回 agentId")
		}
		agentID = agentRes.AgentID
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

	// 数字伙伴创建时不建 IM 用户：digitalId 是平台 UUID，工号（IM user_id）留空，
	// 等用户手动调「申请工号」接口才生成。未申请前不进 IM，只在开放平台内可配置。
	digitalID := uuid.New().String()
	// 未传头像用默认数字伙伴头像；显式兜底，不依赖 AutoMigrate 是否同步了列默认值。
	avatar := in.Avatar
	if avatar == "" {
		avatar = digitalmodels.DefaultDigitalAvatar
	}

	partner := digitalmodels.OpenDigital{
		DigitalID:   digitalID,
		OwnerID:     in.OwnerId,
		AgentID:     agentID,
		Runtime:     in.Runtime,
		Visibility:  visibility,
		Source:      in.Source,
		Name:        in.Name,
		Description: in.Description,
		Avatar:      avatar,
		Status:      digitalmodels.DigitalStatusUnpublished,
		Version:     1,
	}
	res := &CreateDigitalRes{DigitalId: partner.DigitalID, Avatar: avatar}
	if in.Runtime == digitalmodels.DigitalRuntimeExternal {
		digitalKey, digitalSecret := newExternalCredentials()
		partner.DigitalKey = digitalKey
		partner.DigitalSecret = digitalSecret
		res.DigitalKey = digitalKey
		res.DigitalSecret = digitalSecret
	}
	if err := db.Create(&partner).Error; err != nil {
		// 大脑已建但渠道落库失败：回收自动创建的大脑（外部显式传入的 agentId 不动）。
		if agentID != "" && agentID != in.AgentId {
			_, _ = agent.DeleteAgentApi(ctx, nil, &agenttype.DeleteAgentReq{AgentID: agentID})
		}
		return nil, errors.New("创建数字伙伴失败")
	}
	logger.Info(model.LogMsg{Text: "数字伙伴已创建", Data: map[string]any{"digitalId": partner.DigitalID, "agentId": agentID}})
	return res, nil
}

func GetDigitalByUserID(ctx context.Context, db *gorm.DB, in *GetDigitalByUserIDReq) (*GetDigitalByUserIDRes, error) {
	if in.DigitalUserId == "" {
		return &GetDigitalByUserIDRes{Found: false}, nil
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where("user_id = ?", in.DigitalUserId).First(&partner).Error; err != nil {
		return &GetDigitalByUserIDRes{Found: false}, nil
	}
	return &GetDigitalByUserIDRes{
		Found:         true,
		DigitalId:     partner.DigitalID,
		DigitalKey:    partner.DigitalKey,
		DigitalUserId: partner.UserID,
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
		DigitalId:     in.DigitalId,
		DigitalUserId: digital.UserID,
		Runtime:       digital.Runtime,
		AgentId:       digital.AgentID,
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

	list := make([]DigitalItem, 0, len(rows))
	for _, row := range rows {
		item := DigitalItem{
			DigitalId:   row.DigitalID,
			Name:        row.Name,
			Description: row.Description,
			Avatar:      row.Avatar,
			OwnerId:     row.OwnerID,
			AgentId:     row.AgentID,
			Runtime:     row.Runtime,
			Visibility:  row.Visibility,
			Status:      int32(row.Status),
			Source:      row.Source,
			CreatedAt:   row.CreatedAt.Unix(),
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
	if in.Status != 0 && in.Status != int32(digitalmodels.DigitalStatusPublished) && in.Status != int32(digitalmodels.DigitalStatusUnpublished) {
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

	updates := map[string]any{"version": gorm.Expr("version + 1")}
	if in.Name != "" {
		updates["name"] = in.Name
		// 已申请工号才同步到 IM；未申请的数字伙伴只在平台本地表有展示信息。
		if partner.UserID != "" {
			if _, err := account.UserUpdateDisplayApi(ctx, nil, &accounttype.UserUpdateDisplayReq{
				UserID:   partner.UserID,
				NickName: in.Name,
			}); err != nil {
				return nil, errors.New("更新名称失败")
			}
		}
	}
	if in.Status != 0 && in.Status != int32(partner.Status) {
		// status 变化要联动大脑与 IM 账号：发布=启用，未发布=停用。
		publishing := in.Status == int32(digitalmodels.DigitalStatusPublished)
		if err := applyDigitalModuleStatus(ctx, &partner, publishing); err != nil {
			return nil, err
		}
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

// applyDigitalModuleStatus 联动 Agent 与 IM 账号到发布/未发布对应状态。
// publishing=true 启用（Agent=1、user=1），false 停用（Agent=2、user=2）；缺失模块跳过。
func applyDigitalModuleStatus(ctx context.Context, partner *digitalmodels.OpenDigital, publishing bool) error {
	agentStatus := agenttype.AgentStatusDisabled
	userStatus := accounttype.UserStatusDisabled
	if publishing {
		agentStatus = agenttype.AgentStatusEnabled
		userStatus = accounttype.UserStatusNormal
	}
	if partner.AgentID != "" {
		if _, err := agent.UpdateAgentApi(ctx, nil, &agenttype.UpdateAgentReq{
			AgentID: partner.AgentID,
			Status:  agentStatus,
		}); err != nil {
			return errors.New("切换大脑状态失败")
		}
	}
	if partner.UserID != "" {
		if _, err := account.UpdateUsersStatusApi(ctx, nil, &accounttype.UpdateUsersStatusReq{
			UserIDs: []string{partner.UserID},
			Status:  userStatus,
		}); err != nil {
			return errors.New("切换 IM 状态失败")
		}
	}
	return nil
}

func newExternalCredentials() (digitalKey, digitalSecret string) {
	digitalKey = fmt.Sprintf("dig_%s", uuid.New().String()[:8])
	digitalSecret = uuid.New().String() + uuid.New().String()
	return digitalKey, digitalSecret
}
