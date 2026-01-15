package cache

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Cache 缓存接口
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	Clear()
	Size() int
}

// MemoryCache 内存缓存
type MemoryCache struct {
	items map[string]*cacheItem
	mu    sync.RWMutex
}

type cacheItem struct {
	value      interface{}
	expiration int64
}

// NewMemoryCache 创建内存缓存
func NewMemoryCache() *MemoryCache {
	cache := &MemoryCache{
		items: make(map[string]*cacheItem),
	}

	// 启动清理协程
	go cache.cleanupExpired()

	return cache
}

// Get 获取缓存
func (mc *MemoryCache) Get(key string) (interface{}, bool) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	item, exists := mc.items[key]
	if !exists {
		return nil, false
	}

	// 检查是否过期
	if time.Now().UnixNano() > item.expiration {
		return nil, false
	}

	return item.value, true
}

// Set 设置缓存
func (mc *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	var expiration int64
	if ttl > 0 {
		expiration = time.Now().Add(ttl).UnixNano()
	} else {
		expiration = time.Now().Add(24 * time.Hour).UnixNano() // 默认24小时
	}

	mc.items[key] = &cacheItem{
		value:      value,
		expiration: expiration,
	}
}

// Delete 删除缓存
func (mc *MemoryCache) Delete(key string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	delete(mc.items, key)
}

// Clear 清空缓存
func (mc *MemoryCache) Clear() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.items = make(map[string]*cacheItem)
}

// Size 获取缓存大小
func (mc *MemoryCache) Size() int {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	return len(mc.items)
}

// cleanupExpired 清理过期缓存
func (mc *MemoryCache) cleanupExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		mc.mu.Lock()
		now := time.Now().UnixNano()
		for key, item := range mc.items {
			if now > item.expiration {
				delete(mc.items, key)
			}
		}
		mc.mu.Unlock()
	}
}

// SearchCache 检索缓存
type SearchCache struct {
	cache       Cache
	mu          sync.RWMutex
	hitCount    int64
	missCount   int64
	totalCount  int64
}

// CachedSearchResult 缓存的检索结果
type CachedSearchResult struct {
	Query       string      `json:"query"`
	Results     interface{} `json:"results"`
	ResultCount int         `json:"result_count"`
	CachedAt    time.Time   `json:"cached_at"`
	TTL         time.Duration `json:"ttl"`
}

// NewSearchCache 创建检索缓存
func NewSearchCache(cacheSize int) *SearchCache {
	// 使用内存缓存
	cache := NewMemoryCache()

	return &SearchCache{
		cache: cache,
	}
}

// Get 获取缓存
func (sc *SearchCache) Get(query string) (*CachedSearchResult, bool) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.totalCount++

	value, exists := sc.cache.Get(query)
	if !exists {
		sc.missCount++
		return nil, false
	}

	sc.hitCount++

	result, ok := value.(*CachedSearchResult)
	if !ok {
		sc.missCount++
		return nil, false
	}

	return result, true
}

// Set 设置缓存
func (sc *SearchCache) Set(query string, results interface{}, resultCount int, ttl time.Duration) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	cachedResult := &CachedSearchResult{
		Query:       query,
		Results:     results,
		ResultCount: resultCount,
		CachedAt:    time.Now(),
		TTL:         ttl,
	}

	sc.cache.Set(query, cachedResult, ttl)
}

// Delete 删除缓存
func (sc *SearchCache) Delete(query string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.cache.Delete(query)
}

// Clear 清空缓存
func (sc *SearchCache) Clear() {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.cache.Clear()

	// 重置统计
	sc.hitCount = 0
	sc.missCount = 0
	sc.totalCount = 0
}

// Size 获取缓存大小
func (sc *SearchCache) Size() int {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	return sc.cache.Size()
}

// GetStats 获取缓存统计信息
func (sc *SearchCache) GetStats() map[string]interface{} {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	hitRate := 0.0
	if sc.totalCount > 0 {
		hitRate = float64(sc.hitCount) / float64(sc.totalCount) * 100
	}

	return map[string]interface{}{
		"size":       sc.cache.Size(),
		"hit_count":  sc.hitCount,
		"miss_count": sc.missCount,
		"total_count": sc.totalCount,
		"hit_rate":   hitRate,
	}
}

// InvalidatePattern 失效匹配模式的缓存
func (sc *SearchCache) InvalidatePattern(pattern string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	// 简化版：清空所有缓存
	// 实际应用中应该实现模式匹配
	sc.cache.Clear()
}

// ExportCache 导出缓存
func (sc *SearchCache) ExportCache() ([]byte, error) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	// 这里简化处理，实际应用中需要遍历缓存并序列化
	stats := sc.GetStats()
	return json.MarshalIndent(stats, "", "  ")
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Enabled         bool          `json:"enabled"`
	DefaultTTL      time.Duration `json:"default_ttl"`
	MaxSize         int           `json:"max_size"`
	CleanupInterval time.Duration `json:"cleanup_interval"`
}

// DefaultCacheConfig 默认缓存配置
func DefaultCacheConfig() *CacheConfig {
	return &CacheConfig{
		Enabled:         true,
		DefaultTTL:      5 * time.Minute,
		MaxSize:         1000,
		CleanupInterval: 5 * time.Minute,
	}
}

// PerformanceMonitor 性能监控器
type PerformanceMonitor struct {
	metrics map[string]*PerformanceMetric
	mu      sync.RWMutex
}

// PerformanceMetric 性能指标
type PerformanceMetric struct {
	Name        string                 `json:"name"`
	CallCount   int64                  `json:"call_count"`
	TotalTime   time.Duration          `json:"total_time"`
	AvgTime     time.Duration          `json:"avg_time"`
	MinTime     time.Duration          `json:"min_time"`
	MaxTime     time.Duration          `json:"max_time"`
	ErrorCount  int64                  `json:"error_count"`
	LastError   string                 `json:"last_error"`
	LastUpdate  time.Time              `json:"last_update"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// NewPerformanceMonitor 创建性能监控器
func NewPerformanceMonitor() *PerformanceMonitor {
	return &PerformanceMonitor{
		metrics: make(map[string]*PerformanceMetric),
	}
}

// Record 记录性能指标
func (pm *PerformanceMonitor) Record(name string, duration time.Duration, err error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	metric, exists := pm.metrics[name]
	if !exists {
		metric = &PerformanceMetric{
			Name:       name,
			MinTime:    duration,
			MaxTime:    duration,
			Metadata:   make(map[string]interface{}),
			LastUpdate: time.Now(),
		}
		pm.metrics[name] = metric
	}

	metric.CallCount++
	metric.TotalTime += duration
	metric.AvgTime = metric.TotalTime / time.Duration(metric.CallCount)

	if duration < metric.MinTime {
		metric.MinTime = duration
	}
	if duration > metric.MaxTime {
		metric.MaxTime = duration
	}

	if err != nil {
		metric.ErrorCount++
		metric.LastError = err.Error()
	}

	metric.LastUpdate = time.Now()
}

// GetMetric 获取性能指标
func (pm *PerformanceMonitor) GetMetric(name string) (*PerformanceMetric, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	metric, exists := pm.metrics[name]
	if !exists {
		return nil, fmt.Errorf("metric not found: %s", name)
	}

	// 返回副本
	copy := *metric
	copy.Metadata = make(map[string]interface{})
	for k, v := range metric.Metadata {
		copy.Metadata[k] = v
	}

	return &copy, nil
}

// GetAllMetrics 获取所有性能指标
func (pm *PerformanceMonitor) GetAllMetrics() []*PerformanceMetric {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	metrics := make([]*PerformanceMetric, 0, len(pm.metrics))
	for _, m := range pm.metrics {
		// 返回副本
		copy := *m
		copy.Metadata = make(map[string]interface{})
		for k, v := range m.Metadata {
			copy.Metadata[k] = v
		}
		metrics = append(metrics, &copy)
	}

	return metrics
}

// GetStats 获取统计信息
func (pm *PerformanceMonitor) GetStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	totalCalls := int64(0)
	totalTime := time.Duration(0)
	totalErrors := int64(0)

	for _, metric := range pm.metrics {
		totalCalls += metric.CallCount
		totalTime += metric.TotalTime
		totalErrors += metric.ErrorCount
	}

	avgTime := time.Duration(0)
	errorRate := 0.0
	if totalCalls > 0 {
		avgTime = totalTime / time.Duration(totalCalls)
		errorRate = float64(totalErrors) / float64(totalCalls) * 100
	}

	return map[string]interface{}{
		"total_metrics": len(pm.metrics),
		"total_calls":   totalCalls,
		"total_time":    totalTime,
		"avg_time":      avgTime,
		"total_errors":  totalErrors,
		"error_rate":    errorRate,
	}
}

// Clear 清空指标
func (pm *PerformanceMonitor) Clear() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.metrics = make(map[string]*PerformanceMetric)
}

// ClearMetric 清空指定指标
func (pm *PerformanceMonitor) ClearMetric(name string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	delete(pm.metrics, name)
}

// GetSlowOperations 获取慢操作
func (pm *PerformanceMonitor) GetSlowOperations(threshold time.Duration) []*PerformanceMetric {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	slow := make([]*PerformanceMetric, 0)
	for _, metric := range pm.metrics {
		if metric.AvgTime > threshold {
			// 返回副本
			copy := *metric
			copy.Metadata = make(map[string]interface{})
			for k, v := range metric.Metadata {
				copy.Metadata[k] = v
			}
			slow = append(slow, &copy)
		}
	}

	return slow
}

// GetErrorOperations 获取错误操作
func (pm *PerformanceMonitor) GetErrorOperations() []*PerformanceMetric {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	errors := make([]*PerformanceMetric, 0)
	for _, metric := range pm.metrics {
		if metric.ErrorCount > 0 {
			// 返回副本
			copy := *metric
			copy.Metadata = make(map[string]interface{})
			for k, v := range metric.Metadata {
				copy.Metadata[k] = v
			}
			errors = append(errors, &copy)
		}
	}

	return errors
}