package batch

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// BatchManager 批量管理器
type BatchManager struct {
	operations map[string]*BatchOperation // operation_id -> BatchOperation
	mu         sync.RWMutex
}

// BatchOperation 批量操作
type BatchOperation struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"`         // import, export
	Status       string                 `json:"status"`       // pending, processing, completed, failed
	Progress     float64                `json:"progress"`     // 0-100
	Total        int                    `json:"total"`
	Processed    int                    `json:"processed"`
	Failed       int                    `json:"failed"`
	Success      int                    `json:"success"`
	FilePath     string                 `json:"file_path"`
	Format       string                 `json:"format"`       // json, csv
	Error        string                 `json:"error"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	CompletedAt  *time.Time             `json:"completed_at"`
}

// ImportItem 导入项
type ImportItem struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Category    string                 `json:"category"`
	Keywords    []string               `json:"keywords"`
	Problem     string                 `json:"problem"`
	Symptoms    []string               `json:"symptoms"`
	Cause       string                 `json:"cause"`
	Solution    string                 `json:"solution"`
	Prevention  string                 `json:"prevention"`
	References  []string               `json:"references"`
	Priority    int                    `json:"priority"`
	Confidence  float64                `json:"confidence"`
	Metadata    map[string]string      `json:"metadata"`
}

// ExportItem 导出项
type ExportItem struct {
	ImportItem
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewBatchManager 创建批量管理器
func NewBatchManager() *BatchManager {
	return &BatchManager{
		operations: make(map[string]*BatchOperation),
	}
}

// CreateImportOperation 创建导入操作
func (bm *BatchManager) CreateImportOperation(filePath, format string) *BatchOperation {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	id := fmt.Sprintf("import-%d", time.Now().Unix())

	operation := &BatchOperation{
		ID:        id,
		Type:      "import",
		Status:    "pending",
		Progress:  0,
		FilePath:  filePath,
		Format:    format,
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	bm.operations[id] = operation
	return operation
}

// CreateExportOperation 创建导出操作
func (bm *BatchManager) CreateExportOperation(filePath, format string) *BatchOperation {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	id := fmt.Sprintf("export-%d", time.Now().Unix())

	operation := &BatchOperation{
		ID:        id,
		Type:      "export",
		Status:    "pending",
		Progress:  0,
		FilePath:  filePath,
		Format:    format,
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	bm.operations[id] = operation
	return operation
}

// GetOperation 获取操作
func (bm *BatchManager) GetOperation(id string) (*BatchOperation, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	operation, exists := bm.operations[id]
	if !exists {
		return nil, fmt.Errorf("operation not found: %s", id)
	}

	// 返回副本
	copy := *operation
	copy.Metadata = make(map[string]interface{})
	for k, v := range operation.Metadata {
		copy.Metadata[k] = v
	}

	return &copy, nil
}

// UpdateOperation 更新操作
func (bm *BatchManager) UpdateOperation(operation *BatchOperation) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	if _, exists := bm.operations[operation.ID]; !exists {
		return fmt.Errorf("operation not found: %s", operation.ID)
	}

	operation.UpdatedAt = time.Now()
	bm.operations[operation.ID] = operation

	return nil
}

// DeleteOperation 删除操作
func (bm *BatchManager) DeleteOperation(id string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	if _, exists := bm.operations[id]; !exists {
		return fmt.Errorf("operation not found: %s", id)
	}

	delete(bm.operations, id)
	return nil
}

// ListOperations 列出操作
func (bm *BatchManager) ListOperations(opType string) []*BatchOperation {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	operations := make([]*BatchOperation, 0)
	for _, op := range bm.operations {
		if opType == "" || op.Type == opType {
			// 返回副本
			copy := *op
			copy.Metadata = make(map[string]interface{})
			for k, v := range op.Metadata {
				copy.Metadata[k] = v
			}
			operations = append(operations, &copy)
		}
	}

	return operations
}

// ImportFromJSON 从JSON导入
func (bm *BatchManager) ImportFromJSON(filePath string, processFunc func(*ImportItem) error) (*BatchOperation, error) {
	operation := bm.CreateImportOperation(filePath, "json")

	// 更新状态
	operation.Status = "processing"
	bm.UpdateOperation(operation)

	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 解析JSON
	var items []*ImportItem
	if err := json.Unmarshal(data, &items); err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 处理每个项目
	operation.Total = len(items)
	for i, item := range items {
		if err := processFunc(item); err != nil {
			operation.Failed++
			operation.Error = fmt.Sprintf("Failed to process item %s: %v", item.ID, err)
		} else {
			operation.Success++
		}
		operation.Processed++
		operation.Progress = float64(operation.Processed) / float64(operation.Total) * 100
		bm.UpdateOperation(operation)
	}

	// 完成操作
	operation.Status = "completed"
	now := time.Now()
	operation.CompletedAt = &now
	bm.UpdateOperation(operation)

	return operation, nil
}

// ImportFromCSV 从CSV导入
func (bm *BatchManager) ImportFromCSV(filePath string, processFunc func(*ImportItem) error) (*BatchOperation, error) {
	operation := bm.CreateImportOperation(filePath, "csv")

	// 更新状态
	operation.Status = "processing"
	bm.UpdateOperation(operation)

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}
	defer file.Close()

	// 读取CSV
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	if len(records) < 2 {
		operation.Status = "failed"
		operation.Error = "CSV file is empty or has no data"
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, fmt.Errorf("CSV file is empty or has no data")
	}

	// 解析CSV（假设第一行是标题）
	headers := records[0]
	operation.Total = len(records) - 1

	for i, record := range records[1:] {
		item := &ImportItem{}

		// 简单的CSV解析
		for j, value := range record {
			if j < len(headers) {
				switch strings.ToLower(headers[j]) {
				case "id":
					item.ID = value
				case "title":
					item.Title = value
				case "category":
					item.Category = value
				case "keywords":
					item.Keywords = strings.Split(value, ",")
				case "problem":
					item.Problem = value
				case "symptoms":
					item.Symptoms = strings.Split(value, ",")
				case "cause":
					item.Cause = value
				case "solution":
					item.Solution = value
				case "prevention":
					item.Prevention = value
				case "priority":
					if value != "" {
						fmt.Sscanf(value, "%d", &item.Priority)
					}
				}
			}
		}

		// 处理项目
		if err := processFunc(item); err != nil {
			operation.Failed++
			operation.Error = fmt.Sprintf("Failed to process item %s: %v", item.ID, err)
		} else {
			operation.Success++
		}
		operation.Processed++
		operation.Progress = float64(operation.Processed) / float64(operation.Total) * 100
		bm.UpdateOperation(operation)
	}

	// 完成操作
	operation.Status = "completed"
	now := time.Now()
	operation.CompletedAt = &now
	bm.UpdateOperation(operation)

	return operation, nil
}

// ExportToJSON 导出到JSON
func (bm *BatchManager) ExportToJSON(filePath string, items []*ExportItem) (*BatchOperation, error) {
	operation := bm.CreateExportOperation(filePath, "json")

	// 更新状态
	operation.Status = "processing"
	bm.UpdateOperation(operation)

	// 序列化
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 写入文件
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 完成操作
	operation.Status = "completed"
	operation.Total = len(items)
	operation.Success = len(items)
	operation.Progress = 100
	now := time.Now()
	operation.CompletedAt = &now
	bm.UpdateOperation(operation)

	return operation, nil
}

// ExportToCSV 导出到CSV
func (bm *BatchManager) ExportToCSV(filePath string, items []*ExportItem) (*BatchOperation, error) {
	operation := bm.CreateExportOperation(filePath, "csv")

	// 更新状态
	operation.Status = "processing"
	bm.UpdateOperation(operation)

	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 创建文件
	file, err := os.Create(filePath)
	if err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}
	defer file.Close()

	// 创建CSV写入器
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入标题
	headers := []string{"ID", "Title", "Category", "Keywords", "Problem", "Symptoms", "Cause", "Solution", "Prevention", "Priority", "Confidence", "CreatedAt", "UpdatedAt"}
	if err := writer.Write(headers); err != nil {
		operation.Status = "failed"
		operation.Error = err.Error()
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, err
	}

	// 写入数据
	operation.Total = len(items)
	for i, item := range items {
		record := []string{
			item.ID,
			item.Title,
			item.Category,
			strings.Join(item.Keywords, ","),
			item.Problem,
			strings.Join(item.Symptoms, ","),
			item.Cause,
			item.Solution,
			item.Prevention,
			fmt.Sprintf("%d", item.Priority),
			fmt.Sprintf("%.2f", item.Confidence),
			item.CreatedAt.Format(time.RFC3339),
			item.UpdatedAt.Format(time.RFC3339),
		}

		if err := writer.Write(record); err != nil {
			operation.Failed++
		} else {
			operation.Success++
		}
		operation.Processed++
		operation.Progress = float64(operation.Processed) / float64(operation.Total) * 100
		bm.UpdateOperation(operation)
	}

	// 完成操作
	operation.Status = "completed"
	now := time.Now()
	operation.CompletedAt = &now
	bm.UpdateOperation(operation)

	return operation, nil
}

// GetStats 获取统计信息
func (bm *BatchManager) GetStats() map[string]interface{} {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	totalOps := len(bm.operations)
	importOps := 0
	exportOps := 0
	completedOps := 0
	failedOps := 0

	for _, op := range bm.operations {
		if op.Type == "import" {
			importOps++
		} else if op.Type == "export" {
			exportOps++
		}

		if op.Status == "completed" {
			completedOps++
		} else if op.Status == "failed" {
			failedOps++
		}
	}

	return map[string]interface{}{
		"total_operations":   totalOps,
		"import_operations":  importOps,
		"export_operations":  exportOps,
		"completed_operations": completedOps,
		"failed_operations":  failedOps,
	}
}

// CleanupOldOperations 清理旧操作
func (bm *BatchManager) CleanupOldOperations(maxAge time.Duration) int {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	threshold := time.Now().Add(-maxAge)
	deleted := 0

	for id, op := range bm.operations {
		if op.CompletedAt != nil && op.CompletedAt.Before(threshold) {
			delete(bm.operations, id)
			deleted++
		}
	}

	return deleted
}

// ValidateImportItem 验证导入项
func (bm *BatchManager) ValidateImportItem(item *ImportItem) error {
	if item.ID == "" {
		return fmt.Errorf("ID is required")
	}
	if item.Title == "" {
		return fmt.Errorf("Title is required")
	}
	if item.Problem == "" {
		return fmt.Errorf("Problem is required")
	}
	if item.Solution == "" {
		return fmt.Errorf("Solution is required")
	}
	if item.Priority < 1 || item.Priority > 10 {
		return fmt.Errorf("Priority must be between 1 and 10")
	}
	if item.Confidence < 0 || item.Confidence > 1 {
		return fmt.Errorf("Confidence must be between 0 and 1")
	}

	return nil
}

// ReadImportFile 读取导入文件
func (bm *BatchManager) ReadImportFile(filePath string) ([]*ImportItem, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".json":
		return bm.readJSONFile(filePath)
	case ".csv":
		return bm.readCSVFile(filePath)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
}

// readJSONFile 读取JSON文件
func (bm *BatchManager) readJSONFile(filePath string) ([]*ImportItem, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var items []*ImportItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}

	return items, nil
}

// readCSVFile 读取CSV文件
func (bm *BatchManager) readCSVFile(filePath string) ([]*ImportItem, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data")
	}

	headers := records[0]
	items := make([]*ImportItem, 0)

	for _, record := range records[1:] {
		item := &ImportItem{}

		for j, value := range record {
			if j < len(headers) {
				switch strings.ToLower(headers[j]) {
				case "id":
					item.ID = value
				case "title":
					item.Title = value
				case "category":
					item.Category = value
				case "keywords":
					item.Keywords = strings.Split(value, ",")
				case "problem":
					item.Problem = value
				case "symptoms":
					item.Symptoms = strings.Split(value, ",")
				case "cause":
					item.Cause = value
				case "solution":
					item.Solution = value
				case "prevention":
					item.Prevention = value
				case "priority":
					if value != "" {
						fmt.Sscanf(value, "%d", &item.Priority)
					}
				}
			}
		}

		items = append(items, item)
	}

	return items, nil
}

// WriteExportFile 写入导出文件
func (bm *BatchManager) WriteExportFile(filePath string, items []*ExportItem) error {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".json":
		return bm.writeJSONFile(filePath, items)
	case ".csv":
		return bm.writeCSVFile(filePath, items)
	default:
		return fmt.Errorf("unsupported file format: %s", ext)
	}
}

// writeJSONFile 写入JSON文件
func (bm *BatchManager) writeJSONFile(filePath string, items []*ExportItem) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// writeCSVFile 写入CSV文件
func (bm *BatchManager) writeCSVFile(filePath string, items []*ExportItem) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"ID", "Title", "Category", "Keywords", "Problem", "Symptoms", "Cause", "Solution", "Prevention", "Priority", "Confidence", "CreatedAt", "UpdatedAt"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, item := range items {
		record := []string{
			item.ID,
			item.Title,
			item.Category,
			strings.Join(item.Keywords, ","),
			item.Problem,
			strings.Join(item.Symptoms, ","),
			item.Cause,
			item.Solution,
			item.Prevention,
			fmt.Sprintf("%d", item.Priority),
			fmt.Sprintf("%.2f", item.Confidence),
			item.CreatedAt.Format(time.RFC3339),
			item.UpdatedAt.Format(time.RFC3339),
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// StreamImport 流式导入
func (bm *BatchManager) StreamImport(reader io.Reader, format string, processFunc func(*ImportItem) error) (*BatchOperation, error) {
	operation := bm.CreateImportOperation("", format)

	// 更新状态
	operation.Status = "processing"
	bm.UpdateOperation(operation)

	var items []*ImportItem
	var err error

	switch format {
	case "json":
		data, err := io.ReadAll(reader)
		if err != nil {
			operation.Status = "failed"
			operation.Error = err.Error()
			now := time.Now()
			operation.CompletedAt = &now
			bm.UpdateOperation(operation)
			return operation, err
		}
		if err := json.Unmarshal(data, &items); err != nil {
			operation.Status = "failed"
			operation.Error = err.Error()
			now := time.Now()
			operation.CompletedAt = &now
			bm.UpdateOperation(operation)
			return operation, err
		}
	case "csv":
		csvReader := csv.NewReader(reader)
		records, err := csvReader.ReadAll()
		if err != nil {
			operation.Status = "failed"
			operation.Error = err.Error()
			now := time.Now()
			operation.CompletedAt = &now
			bm.UpdateOperation(operation)
			return operation, err
		}

		if len(records) < 2 {
			operation.Status = "failed"
			operation.Error = "CSV data is empty"
			now := time.Now()
			operation.CompletedAt = &now
			bm.UpdateOperation(operation)
			return operation, fmt.Errorf("CSV data is empty")
		}

		headers := records[0]
		items = make([]*ImportItem, 0)

		for _, record := range records[1:] {
			item := &ImportItem{}

			for j, value := range record {
				if j < len(headers) {
					switch strings.ToLower(headers[j]) {
					case "id":
						item.ID = value
					case "title":
						item.Title = value
					case "category":
						item.Category = value
					case "keywords":
						item.Keywords = strings.Split(value, ",")
					case "problem":
						item.Problem = value
					case "symptoms":
						item.Symptoms = strings.Split(value, ",")
					case "cause":
						item.Cause = value
					case "solution":
						item.Solution = value
					case "prevention":
						item.Prevention = value
					case "priority":
						if value != "" {
							fmt.Sscanf(value, "%d", &item.Priority)
						}
					}
				}
			}

			items = append(items, item)
		}
	default:
		operation.Status = "failed"
		operation.Error = fmt.Sprintf("unsupported format: %s", format)
		now := time.Now()
		operation.CompletedAt = &now
		bm.UpdateOperation(operation)
		return operation, fmt.Errorf("unsupported format: %s", format)
	}

	// 处理每个项目
	operation.Total = len(items)
	for _, item := range items {
		if err := processFunc(item); err != nil {
			operation.Failed++
			operation.Error = fmt.Sprintf("Failed to process item %s: %v", item.ID, err)
		} else {
			operation.Success++
		}
		operation.Processed++
		operation.Progress = float64(operation.Processed) / float64(operation.Total) * 100
		bm.UpdateOperation(operation)
	}

	// 完成操作
	operation.Status = "completed"
	now := time.Now()
	operation.CompletedAt = &now
	bm.UpdateOperation(operation)

	return operation, nil
}