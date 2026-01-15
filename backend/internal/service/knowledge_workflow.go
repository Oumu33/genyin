package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// KnowledgeStatus 知识状态
type KnowledgeStatus string

const (
	StatusDraft     KnowledgeStatus = "draft"     // 草稿
	StatusPending   KnowledgeStatus = "pending"   // 待审核
	StatusPublished KnowledgeStatus = "published" // 已发布
	StatusRejected  KnowledgeStatus = "rejected"  // 已拒绝
	StatusArchived  KnowledgeStatus = "archived"  // 已归档
)

// KnowledgeVersion 知识版本
type KnowledgeVersion struct {
	VersionID   string         `json:"version_id"`   // 版本ID
	KnowledgeID string         `json:"knowledge_id"` // 知识条目ID
	Version     int            `json:"version"`      // 版本号
	Item        *KnowledgeItem `json:"item"`         // 知识内容
	Status      KnowledgeStatus `json:"status"`      // 状态
	CreatedBy   string         `json:"created_by"`   // 创建人
	ReviewedBy  string         `json:"reviewed_by"`  // 审核人
	ReviewedAt  *time.Time     `json:"reviewed_at"`  // 审核时间
	Comment     string         `json:"comment"`      // 审核意见
	CreatedAt   time.Time      `json:"created_at"`   // 创建时间
}

// KnowledgeWorkflow 知识工作流管理
type KnowledgeWorkflow struct {
	workflowDir string
	versions    map[string][]*KnowledgeVersion // knowledge_id -> versions
	mu          sync.RWMutex
}

// NewKnowledgeWorkflow 创建知识工作流管理器
func NewKnowledgeWorkflow(workflowDir string) (*KnowledgeWorkflow, error) {
	wf := &KnowledgeWorkflow{
		workflowDir: workflowDir,
		versions:    make(map[string][]*KnowledgeVersion),
	}

	// 确保目录存在
	if err := os.MkdirAll(workflowDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workflow directory: %w", err)
	}

	// 加载版本历史
	if err := wf.load(); err != nil {
		return nil, err
	}

	return wf, nil
}

// load 加载版本历史
func (wf *KnowledgeWorkflow) load() error {
	files, err := filepath.Glob(filepath.Join(wf.workflowDir, "*.json"))
	if err != nil {
		return err
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		var versions []*KnowledgeVersion
		if err := json.Unmarshal(data, &versions); err != nil {
			continue
		}

		for _, version := range versions {
			wf.versions[version.KnowledgeID] = append(wf.versions[version.KnowledgeID], version)
		}
	}

	return nil
}

// CreateDraft 创建草稿
func (wf *KnowledgeWorkflow) CreateDraft(item *KnowledgeItem, createdBy string) (*KnowledgeVersion, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	// 获取当前最新版本号
	versions := wf.versions[item.ID]
	versionNum := 1
	if len(versions) > 0 {
		versionNum = versions[len(versions)-1].Version + 1
	}

	// 创建新版本
	version := &KnowledgeVersion{
		VersionID:   fmt.Sprintf("%s-v%d", item.ID, versionNum),
		KnowledgeID: item.ID,
		Version:     versionNum,
		Item:        item,
		Status:      StatusDraft,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
	}

	// 保存版本
	wf.versions[item.ID] = append(wf.versions[item.ID], version)

	// 持久化
	if err := wf.saveVersions(item.ID); err != nil {
		return nil, err
	}

	return version, nil
}

// SubmitForReview 提交审核
func (wf *KnowledgeWorkflow) SubmitForReview(knowledgeID string, createdBy string) (*KnowledgeVersion, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists || len(versions) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	// 获取最新版本
	latestVersion := versions[len(versions)-1]

	// 检查状态
	if latestVersion.Status != StatusDraft {
		return nil, fmt.Errorf("only draft can be submitted for review")
	}

	// 更新状态
	latestVersion.Status = StatusPending
	latestVersion.CreatedBy = createdBy
	latestVersion.CreatedAt = time.Now()

	// 持久化
	if err := wf.saveVersions(knowledgeID); err != nil {
		return nil, err
	}

	return latestVersion, nil
}

// Approve 审核通过
func (wf *KnowledgeWorkflow) Approve(knowledgeID, reviewedBy, comment string) (*KnowledgeVersion, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists || len(versions) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	// 获取最新版本
	latestVersion := versions[len(versions)-1]

	// 检查状态
	if latestVersion.Status != StatusPending {
		return nil, fmt.Errorf("only pending version can be approved")
	}

	// 更新状态
	latestVersion.Status = StatusPublished
	latestVersion.ReviewedBy = reviewedBy
	latestVersion.ReviewedAt = &[]time.Time{time.Now()}[0]
	latestVersion.Comment = comment

	// 持久化
	if err := wf.saveVersions(knowledgeID); err != nil {
		return nil, err
	}

	return latestVersion, nil
}

// Reject 审核拒绝
func (wf *KnowledgeWorkflow) Reject(knowledgeID, reviewedBy, comment string) (*KnowledgeVersion, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists || len(versions) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	// 获取最新版本
	latestVersion := versions[len(versions)-1]

	// 检查状态
	if latestVersion.Status != StatusPending {
		return nil, fmt.Errorf("only pending version can be rejected")
	}

	// 更新状态
	latestVersion.Status = StatusRejected
	latestVersion.ReviewedBy = reviewedBy
	latestVersion.ReviewedAt = &[]time.Time{time.Now()}[0]
	latestVersion.Comment = comment

	// 持久化
	if err := wf.saveVersions(knowledgeID); err != nil {
		return nil, err
	}

	return latestVersion, nil
}

// Archive 归档
func (wf *KnowledgeWorkflow) Archive(knowledgeID string) (*KnowledgeVersion, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists || len(versions) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	// 获取最新版本
	latestVersion := versions[len(versions)-1]

	// 检查状态
	if latestVersion.Status != StatusPublished {
		return nil, fmt.Errorf("only published version can be archived")
	}

	// 更新状态
	latestVersion.Status = StatusArchived

	// 持久化
	if err := wf.saveVersions(knowledgeID); err != nil {
		return nil, err
	}

	return latestVersion, nil
}

// GetVersions 获取版本历史
func (wf *KnowledgeWorkflow) GetVersions(knowledgeID string) ([]*KnowledgeVersion, error) {
	wf.mu.RLock()
	defer wf.mu.RUnlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	return versions, nil
}

// GetLatestVersion 获取最新版本
func (wf *KnowledgeWorkflow) GetLatestVersion(knowledgeID string) (*KnowledgeVersion, error) {
	wf.mu.RLock()
	defer wf.mu.RUnlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists || len(versions) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	return versions[len(versions)-1], nil
}

// GetVersion 获取指定版本
func (wf *KnowledgeWorkflow) GetVersion(knowledgeID string, version int) (*KnowledgeVersion, error) {
	wf.mu.RLock()
	defer wf.mu.RUnlock()

	versions, exists := wf.versions[knowledgeID]
	if !exists {
		return nil, fmt.Errorf("knowledge not found: %s", knowledgeID)
	}

	for _, v := range versions {
		if v.Version == version {
			return v, nil
		}
	}

	return nil, fmt.Errorf("version not found: %d", version)
}

// GetPendingReviews 获取待审核列表
func (wf *KnowledgeWorkflow) GetPendingReviews() []*KnowledgeVersion {
	wf.mu.RLock()
	defer wf.mu.RUnlock()

	pending := make([]*KnowledgeVersion, 0)
	for _, versions := range wf.versions {
		for _, version := range versions {
			if version.Status == StatusPending {
				pending = append(pending, version)
			}
		}
	}

	return pending
}

// saveVersions 保存版本历史
func (wf *KnowledgeWorkflow) saveVersions(knowledgeID string) error {
	versions := wf.versions[knowledgeID]

	filePath := filepath.Join(wf.workflowDir, knowledgeID+".json")
	data, err := json.MarshalIndent(versions, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal versions: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write versions file: %w", err)
	}

	return nil
}

// Stats 获取工作流统计
func (wf *KnowledgeWorkflow) Stats() map[string]int {
	wf.mu.RLock()
	defer wf.mu.RUnlock()

	stats := map[string]int{
		"total":      0,
		"draft":      0,
		"pending":    0,
		"published":  0,
		"rejected":   0,
		"archived":   0,
	}

	for _, versions := range wf.versions {
		for _, version := range versions {
			stats["total"]++
			switch version.Status {
			case StatusDraft:
				stats["draft"]++
			case StatusPending:
				stats["pending"]++
			case StatusPublished:
				stats["published"]++
			case StatusRejected:
				stats["rejected"]++
			case StatusArchived:
				stats["archived"]++
			}
		}
	}

	return stats
}