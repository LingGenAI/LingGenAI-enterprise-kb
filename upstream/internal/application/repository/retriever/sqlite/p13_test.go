package sqlite

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// P-13（REQ-10.5/17）：模型端点不可达（无 LLM/Embedding 服务）时，
// 关键词检索（BM25）仍应返回正确结果——降级为"仅检索+原文预览"只读模式的检索基础。
func TestP13_KeywordRetrievalWorksWithoutLLM(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	repo, ok := NewSQLiteRetrieveEngineRepository(db).(*sqliteRepository)
	if !ok {
		t.Fatal("类型断言失败")
	}
	if repo.ftsUnavailable {
		t.Skip("当前构建无 fts5 模块（需 -tags sqlite_fts5）")
	}

	// 插入一条文档元数据与关键词索引（不依赖任何模型端点）
	row := &sqliteEmbedding{
		SourceID: "c1", SourceType: 1, ChunkID: "c1", KnowledgeID: "k1",
		KnowledgeBaseID: "kb1", Content: "设备 ZBK-9000 的额定工作压力为 1.6MPa", Dimension: 1024,
	}
	if err := db.Create(row).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.syncFTS5Insert(db, row); err != nil {
		t.Fatal(err)
	}

	results, err := repo.keywordsRetrieve(t.Context(), types.RetrieveParams{
		Query: "ZBK-9000 额定压力", KnowledgeBaseIDs: []string{"kb1"}, TopK: 5,
	})
	if err != nil {
		t.Fatalf("降级场景关键词检索失败: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("降级场景关键词检索应命中文档")
	}
	if len(results) == 0 || len(results[0].Results) == 0 {
		t.Fatal("降级场景关键词检索应命中文档")
	}
	if results[0].Results[0].KnowledgeID != "k1" || results[0].Results[0].KnowledgeBaseID != "kb1" {
		t.Fatalf("检索结果来源错误: %+v", results[0].Results[0])
	}

	// 越权过滤（P-03）：以未授权 kbID 查询不得返回该文档
	other, err := repo.keywordsRetrieve(t.Context(), types.RetrieveParams{
		Query: "ZBK-9000", KnowledgeBaseIDs: []string{"kb-other"}, TopK: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 越权过滤（P-03）：以未授权 kbID 查询不得返回该文档（空命中集合允许存在，但 Results 必须为空）
	if len(other) > 0 && len(other[0].Results) > 0 {
		t.Fatalf("未授权知识库不应返回结果: %+v", other[0].Results)
	}
}
