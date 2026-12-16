// status.go — 模型运行时状态聚合（T-MODEL-03，REQ-17.4/17.5）。
package modelruntime

import (
	"context"
	"runtime"
	"strconv"
)

// StatusReport 模型运行时状态报告。
type StatusReport struct {
	Endpoints []ModelHealth        `json:"endpoints"`
	Advisories []string           `json:"advisories"` // 内存不足/降级建议
	Catalog   []ModelRecommendation `json:"catalog"`
}

// CollectStatus 聚合端点健康与降级建议（内存不足时给出换小模型/切平台建议）。
func CollectStatus(ctx context.Context, rt Runtime, ramGB int) (*StatusReport, error) {
	health, err := rt.Health(ctx)
	if err != nil {
		return nil, err
	}
	rep := &StatusReport{Endpoints: health, Catalog: rt.Catalog()}
	// 内存压力建议：可用内存低于推荐档位时给降级建议
	for _, m := range rt.Catalog() {
		if m.MinRAMGB > ramGB {
			rep.Advisories = append(rep.Advisories,
				"内存不足："+m.Name+" 需要 "+itoa(m.MinRAMGB)+"GB，建议换更小档位或切换企业平台端点")
		}
	}
	for _, h := range health {
		if !h.OK {
			rep.Advisories = append(rep.Advisories, "端点不可达："+h.Endpoint.BaseURL+"（可切换备用端点或仅关键词检索模式）")
		}
	}
	return rep, nil
}

func itoa(v int) string {
	return strconv.Itoa(v)
}

// HostRAMGB 返回主机物理内存（GB）。
func HostRAMGB() int {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return int(ms.Sys >> 30)
}
