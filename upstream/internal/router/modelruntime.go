// modelruntime.go — 模型运行时实例装配（UP-034）。
package router

import (
	"os"

	"github.com/Tencent/WeKnora/internal/modelruntime"
)

// newModelRuntime 创建 Ollama 运行时（env OLLAMA_BASE_URL 优先，清单从 lgk_models.local.yaml 加载）。
func newModelRuntime() modelruntime.Runtime {
	catalog, _ := modelruntime.LoadCatalog("config/lgk_models.local.yaml")
	return modelruntime.NewOllamaRuntime(os.Getenv("OLLAMA_BASE_URL"), catalog)
}
