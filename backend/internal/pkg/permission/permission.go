package permission

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Permission 权限类型
type Permission string

const (
	PermissionRead   Permission = "read"   // 读取权限
	PermissionWrite  Permission = "write"  // 写入权限
	PermissionDelete Permission = "delete" // 删除权限
	PermissionAdmin  Permission = "admin"  // 管理权限
)

// Role 角色
type Role string

const (
	RoleAdmin     Role = "admin"     // 管理员
	RoleEditor    Role = "editor"    // 编辑者
	RoleViewer    Role = "viewer"    // 查看者
	RoleUser      Role = "user"      // 普通用户
)

// PermissionManager 权限管理器
type PermissionManager struct {
	acl map[string]*AccessControlList // knowledge_id -> ACL
	mu  sync.RWMutex
}

// AccessControlList 访问控制列表
type AccessControlList struct {
	KnowledgeID string                 `json:"knowledge_id"`
	Owner       string                 `json:"owner"`         // 所有者
	Permissions map[string][]Permission `json:"permissions"`  // user_id -> permissions
	Public      bool                   `json:"public"`        // 是否公开
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// NewPermissionManager 创建权限管理器
func NewPermissionManager() *PermissionManager {
	return &PermissionManager{
		acl: make(map[string]*AccessControlList),
	}
}

// CreateACL 创建访问控制列表
func (pm *PermissionManager) CreateACL(knowledgeID, owner string) *AccessControlList {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	acl := &AccessControlList{
		KnowledgeID: knowledgeID,
		Owner:       owner,
		Permissions: make(map[string][]Permission),
		Public:      false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 所有者拥有所有权限
	acl.Permissions[owner] = []Permission{PermissionRead, PermissionWrite, PermissionDelete, PermissionAdmin}

	pm.acl[knowledgeID] = acl
	return acl
}

// GetACL 获取访问控制列表
func (pm *PermissionManager) GetACL(knowledgeID string) (*AccessControlList, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return nil, fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	return acl, nil
}

// DeleteACL 删除访问控制列表
func (pm *PermissionManager) DeleteACL(knowledgeID string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.acl[knowledgeID]; !exists {
		return fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	delete(pm.acl, knowledgeID)
	return nil
}

// CheckPermission 检查权限
func (pm *PermissionManager) CheckPermission(knowledgeID, userID string, requiredPermission Permission) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		// 如果没有ACL，默认为公开（读取权限）
		return requiredPermission == PermissionRead
	}

	// 检查是否公开
	if acl.Public && requiredPermission == PermissionRead {
		return true
	}

	// 检查用户权限
	permissions, exists := acl.Permissions[userID]
	if !exists {
		return false
	}

	for _, perm := range permissions {
		if perm == requiredPermission || perm == PermissionAdmin {
			return true
		}
	}

	return false
}

// GrantPermission 授予权限
func (pm *PermissionManager) GrantPermission(knowledgeID, userID string, permission Permission) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	// 检查是否已经拥有该权限
	for _, perm := range acl.Permissions[userID] {
		if perm == permission {
			return nil // 已经拥有该权限
		}
	}

	acl.Permissions[userID] = append(acl.Permissions[userID], permission)
	acl.UpdatedAt = time.Now()

	return nil
}

// RevokePermission 撤销权限
func (pm *PermissionManager) RevokePermission(knowledgeID, userID string, permission Permission) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	permissions, exists := acl.Permissions[userID]
	if !exists {
		return nil // 没有权限，无需撤销
	}

	// 移除指定权限
	newPermissions := make([]Permission, 0)
	for _, perm := range permissions {
		if perm != permission {
			newPermissions = append(newPermissions, perm)
		}
	}

	if len(newPermissions) == 0 {
		delete(acl.Permissions, userID)
	} else {
		acl.Permissions[userID] = newPermissions
	}

	acl.UpdatedAt = time.Now()

	return nil
}

// SetPublic 设置公开状态
func (pm *PermissionManager) SetPublic(knowledgeID string, public bool) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	acl.Public = public
	acl.UpdatedAt = time.Now()

	return nil
}

// GetAccessibleKnowledge 获取用户可访问的知识列表
func (pm *PermissionManager) GetAccessibleKnowledge(userID string, requiredPermission Permission) []string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	accessible := make([]string, 0)

	for knowledgeID, acl := range pm.acl {
		// 检查是否公开
		if acl.Public && requiredPermission == PermissionRead {
			accessible = append(accessible, knowledgeID)
			continue
		}

		// 检查用户权限
		permissions, exists := acl.Permissions[userID]
		if exists {
			for _, perm := range permissions {
				if perm == requiredPermission || perm == PermissionAdmin {
					accessible = append(accessible, knowledgeID)
					break
				}
			}
		}
	}

	return accessible
}

// GetUserPermissions 获取用户在特定知识上的权限
func (pm *PermissionManager) GetUserPermissions(knowledgeID, userID string) ([]Permission, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return nil, fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	permissions, exists := acl.Permissions[userID]
	if !exists {
		return []Permission{}, nil
	}

	return permissions, nil
}

// GetOwner 获取知识所有者
func (pm *PermissionManager) GetOwner(knowledgeID string) (string, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return "", fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	return acl.Owner, nil
}

// TransferOwnership 转移所有权
func (pm *PermissionManager) TransferOwnership(knowledgeID, currentOwner, newOwner string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	acl, exists := pm.acl[knowledgeID]
	if !exists {
		return fmt.Errorf("ACL not found for knowledge: %s", knowledgeID)
	}

	// 检查当前所有者
	if acl.Owner != currentOwner {
		return fmt.Errorf("not the owner of knowledge: %s", knowledgeID)
	}

	// 转移所有权
	acl.Owner = newOwner

	// 给新所有者授予所有权限
	acl.Permissions[newOwner] = []Permission{PermissionRead, PermissionWrite, PermissionDelete, PermissionAdmin}

	// 移除旧所有者的管理员权限（保留其他权限）
	oldPermissions := make([]Permission, 0)
	for _, perm := range acl.Permissions[currentOwner] {
		if perm != PermissionAdmin {
			oldPermissions = append(oldPermissions, perm)
		}
	}
	if len(oldPermissions) == 0 {
		delete(acl.Permissions, currentOwner)
	} else {
		acl.Permissions[currentOwner] = oldPermissions
	}

	acl.UpdatedAt = time.Now()

	return nil
}

// ExportACL 导出访问控制列表
func (pm *PermissionManager) ExportACL(knowledgeID string) ([]byte, error) {
	acl, err := pm.GetACL(knowledgeID)
	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(acl, "", "  ")
}

// ImportACL 导入访问控制列表
func (pm *PermissionManager) ImportACL(data []byte) error {
	var acl AccessControlList
	if err := json.Unmarshal(data, &acl); err != nil {
		return err
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.acl[acl.KnowledgeID] = &acl
	return nil
}

// GetStats 获取权限统计信息
func (pm *PermissionManager) GetStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	totalACLs := len(pm.acl)
	publicACLs := 0
	totalPermissions := 0

	for _, acl := range pm.acl {
		if acl.Public {
			publicACLs++
		}
		totalPermissions += len(acl.Permissions)
	}

	return map[string]interface{}{
		"total_acls":        totalACLs,
		"public_acls":       publicACLs,
		"private_acls":      totalACLs - publicACLs,
		"total_permissions": totalPermissions,
	}
}

// Cleanup 清理无效的ACL
func (pm *PermissionManager) Cleanup(validKnowledgeIDs []string) int {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	validSet := make(map[string]bool)
	for _, id := range validKnowledgeIDs {
		validSet[id] = true
	}

	deleted := 0
	for knowledgeID := range pm.acl {
		if !validSet[knowledgeID] {
			delete(pm.acl, knowledgeID)
			deleted++
		}
	}

	return deleted
}