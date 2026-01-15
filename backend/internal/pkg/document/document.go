package document

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// DocumentType 文档类型
type DocumentType string

const (
	TypePDF      DocumentType = "pdf"
	TypeWord     DocumentType = "word"
	TypeMarkdown DocumentType = "markdown"
	TypeText     DocumentType = "text"
	TypeHTML     DocumentType = "html"
)

// Document 文档
type Document struct {
	Type     DocumentType `json:"type"`
	Content  string       `json:"content"`
	Title    string       `json:"title"`
	Metadata map[string]string `json:"metadata"`
}

// Chunk 文档分块
type Chunk struct {
	Content   string            `json:"content"`
	Index     int               `json:"index"`
	Position  int               `json:"position"`       // 在原文档中的位置
	Metadata  map[string]string `json:"metadata"`
}

// Parser 文档解析器接口
type Parser interface {
	Parse(data []byte) (*Document, error)
}

// PDFParser PDF解析器
type PDFParser struct{}

func NewPDFParser() *PDFParser {
	return &PDFParser{}
}

func (p *PDFParser) Parse(data []byte) (*Document, error) {
	// 简化的PDF解析（实际应该使用pdf库如unidoc/unipdf）
	// 这里返回占位符实现
	content := string(data)

	// 提取文本（简化版）
	text := extractTextFromPDF(content)

	return &Document{
		Type:    TypePDF,
		Content: text,
		Title:   "PDF Document",
		Metadata: map[string]string{
			"pages": "unknown",
		},
	}, nil
}

// WordParser Word解析器
type WordParser struct{}

func NewWordParser() *WordParser {
	return &WordParser{}
}

func (p *WordParser) Parse(data []byte) (*Document, error) {
	// 简化的Word解析（实际应该使用word库如baliance/gooxml）
	// 这里返回占位符实现
	content := string(data)

	// 提取文本（简化版）
	text := extractTextFromWord(content)

	return &Document{
		Type:    TypeWord,
		Content: text,
		Title:   "Word Document",
		Metadata: map[string]string{
			"format": "docx",
		},
	}, nil
}

// MarkdownParser Markdown解析器
type MarkdownParser struct{}

func NewMarkdownParser() *MarkdownParser {
	return &MarkdownParser{}
}

func (p *MarkdownParser) Parse(data []byte) (*Document, error) {
	content := string(data)

	// 提取标题
	title := extractTitleFromMarkdown(content)

	return &Document{
		Type:    TypeMarkdown,
		Content: content,
		Title:   title,
		Metadata: map[string]string{
			"format": "markdown",
		},
	}, nil
}

// TextParser 文本解析器
type TextParser struct{}

func NewTextParser() *TextParser {
	return &TextParser{}
}

func (p *TextParser) Parse(data []byte) (*Document, error) {
	content := string(data)

	return &Document{
		Type:    TypeText,
		Content: content,
		Title:   "Text Document",
		Metadata: map[string]string{},
	}, nil
}

// DocumentParser 文档解析器管理器
type DocumentParser struct {
	parsers map[DocumentType]Parser
}

// NewDocumentParser 创建文档解析器
func NewDocumentParser() *DocumentParser {
	return &DocumentParser{
		parsers: map[DocumentType]Parser{
			TypePDF:      NewPDFParser(),
			TypeWord:     NewWordParser(),
			TypeMarkdown: NewMarkdownParser(),
			TypeText:     NewTextParser(),
		},
	}
}

// Parse 解析文档
func (dp *DocumentParser) Parse(docType DocumentType, data []byte) (*Document, error) {
	parser, exists := dp.parsers[docType]
	if !exists {
		return nil, fmt.Errorf("unsupported document type: %s", docType)
	}

	return parser.Parse(data)
}

// ParseWithAutoDetection 自动检测文档类型并解析
func (dp *DocumentParser) ParseWithAutoDetection(filename string, data []byte) (*Document, error) {
	docType := detectDocumentType(filename)
	return dp.Parse(docType, data)
}

// detectDocumentType 检测文档类型
func detectDocumentType(filename string) DocumentType {
	lower := strings.ToLower(filename)

	if strings.HasSuffix(lower, ".pdf") {
		return TypePDF
	} else if strings.HasSuffix(lower, ".doc") || strings.HasSuffix(lower, ".docx") {
		return TypeWord
	} else if strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown") {
		return TypeMarkdown
	} else if strings.HasSuffix(lower, ".txt") {
		return TypeText
	}

	return TypeText // 默认为文本
}

// ChunkStrategy 分块策略
type ChunkStrategy string

const (
	ChunkByParagraph ChunkStrategy = "paragraph" // 按段落分块
	ChunkBySentence  ChunkStrategy = "sentence"  // 按句子分块
	ChunkByToken     ChunkStrategy = "token"     // 按token分块
	ChunkByFixed     ChunkStrategy = "fixed"     // 固定大小分块
)

// Chunker 文档分块器
type Chunker struct {
	strategy ChunkStrategy
	chunkSize int
	overlap   int
}

// NewChunker 创建分块器
func NewChunker(strategy ChunkStrategy, chunkSize, overlap int) *Chunker {
	return &Chunker{
		strategy:  strategy,
		chunkSize: chunkSize,
		overlap:   overlap,
	}
}

// Chunk 分块
func (c *Chunker) Chunk(document *Document) ([]*Chunk, error) {
	switch c.strategy {
	case ChunkByParagraph:
		return c.chunkByParagraph(document)
	case ChunkBySentence:
		return c.chunkBySentence(document)
	case ChunkByToken:
		return c.chunkByToken(document)
	case ChunkByFixed:
		return c.chunkByFixed(document)
	default:
		return c.chunkByParagraph(document)
	}
}

// chunkByParagraph 按段落分块
func (c *Chunker) chunkByParagraph(document *Document) ([]*Chunk, error) {
	paragraphs := splitIntoParagraphs(document.Content)
	chunks := make([]*Chunk, 0)

	currentChunk := ""
	position := 0
	index := 0

	for _, paragraph := range paragraphs {
		if len(currentChunk) > 0 && len(currentChunk)+len(paragraph) > c.chunkSize {
			chunks = append(chunks, &Chunk{
				Content:  strings.TrimSpace(currentChunk),
				Index:    index,
				Position: position,
				Metadata: map[string]string{
					"strategy": "paragraph",
				},
			})
			index++
			position += len(currentChunk)
			currentChunk = paragraph
		} else {
			if len(currentChunk) > 0 {
				currentChunk += "\n\n"
			}
			currentChunk += paragraph
		}
	}

	// 添加最后一个块
	if len(currentChunk) > 0 {
		chunks = append(chunks, &Chunk{
			Content:  strings.TrimSpace(currentChunk),
			Index:    index,
			Position: position,
			Metadata: map[string]string{
				"strategy": "paragraph",
			},
		})
	}

	return chunks, nil
}

// chunkBySentence 按句子分块
func (c *Chunker) chunkBySentence(document *Document) ([]*Chunk, error) {
	sentences := splitIntoSentences(document.Content)
	chunks := make([]*Chunk, 0)

	currentChunk := ""
	position := 0
	index := 0

	for _, sentence := range sentences {
		if len(currentChunk) > 0 && len(currentChunk)+len(sentence) > c.chunkSize {
			chunks = append(chunks, &Chunk{
				Content:  strings.TrimSpace(currentChunk),
				Index:    index,
				Position: position,
				Metadata: map[string]string{
					"strategy": "sentence",
				},
			})
			index++
			position += len(currentChunk)
			currentChunk = sentence
		} else {
			currentChunk += " " + sentence
		}
	}

	// 添加最后一个块
	if len(currentChunk) > 0 {
		chunks = append(chunks, &Chunk{
			Content:  strings.TrimSpace(currentChunk),
			Index:    index,
			Position: position,
			Metadata: map[string]string{
				"strategy": "sentence",
			},
		})
	}

	return chunks, nil
}

// chunkByToken 按token分块（简化版，使用字符数）
func (c *Chunker) chunkByToken(document *Document) ([]*Chunk, error) {
	return c.chunkByFixed(document)
}

// chunkByFixed 固定大小分块
func (c *Chunker) chunkByFixed(document *Document) ([]*Chunk, error) {
	content := document.Content
	chunks := make([]*Chunk, 0)

	position := 0
	index := 0

	for position < len(content) {
		end := position + c.chunkSize
		if end > len(content) {
			end = len(content)
		}

		chunkContent := content[position:end]
		chunks = append(chunks, &Chunk{
			Content:  strings.TrimSpace(chunkContent),
			Index:    index,
			Position: position,
			Metadata: map[string]string{
				"strategy": "fixed",
			},
		})

		position += c.chunkSize - c.overlap
		index++
	}

	return chunks, nil
}

// splitIntoParagraphs 分割成段落
func splitIntoParagraphs(text string) []string {
	// 按双换行符分割
	paragraphs := strings.Split(text, "\n\n")

	result := make([]string, 0)
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if len(p) > 0 {
			result = append(result, p)
		}
	}

	return result
}

// splitIntoSentences 分割成句子（简化版）
func splitIntoSentences(text string) []string {
	sentences := make([]string, 0)
	current := ""

	for _, r := range text {
		current += string(r)
		if r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？' {
			if len(strings.TrimSpace(current)) > 0 {
				sentences = append(sentences, strings.TrimSpace(current))
				current = ""
			}
		}
	}

	// 添加最后一个句子
	if len(strings.TrimSpace(current)) > 0 {
		sentences = append(sentences, strings.TrimSpace(current))
	}

	return sentences
}

// extractTextFromPDF 从PDF提取文本（简化版）
func extractTextFromPDF(content string) string {
	// 实际应该使用PDF解析库
	// 这里简化处理，移除二进制字符
	var result strings.Builder
	for _, r := range content {
		if unicode.IsPrint(r) || unicode.IsSpace(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// extractTextFromWord 从Word提取文本（简化版）
func extractTextFromWord(content string) string {
	// 实际应该使用Word解析库
	// 这里简化处理，移除XML标签
	text := content
	text = removeXMLTags(text)
	return text
}

// removeXMLTags 移除XML标签
func removeXMLTags(text string) string {
	var result strings.Builder
	inTag := false

	for _, r := range text {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// extractTitleFromMarkdown 从Markdown提取标题
func extractTitleFromMarkdown(content string) string {
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}

	// 如果没有找到一级标题，尝试第一个标题
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			return strings.TrimLeft(line, "#")
		}
	}

	return "Untitled"
}

// ReadFile 读取文件
func ReadFile(filePath string) ([]byte, error) {
	// 这里应该使用实际的文件读取
	// 由于这是工具函数，实际实现可能需要根据环境调整
	return nil, fmt.Errorf("not implemented")
}

// ReadFromReader 从读取器读取
func ReadFromReader(reader io.Reader) ([]byte, error) {
	return io.ReadAll(reader)
}

// ReadFromBytes 从字节数组读取
func ReadFromBytes(data []byte) ([]byte, error) {
	return data, nil
}