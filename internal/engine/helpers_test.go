package engine

import (
	"testing"
	"yovoice/internal/catalog"
	"yovoice/internal/testkit"
)

// 共用测试辅助，保持各测试文件的简短写法。
var (
	must = testkit.Must
	wav  = testkit.WAV
)

// withUpcoming 在测试期间把需要更新内核的模型并入可用目录，测试结束后恢复，
// 让推荐内核升级前就能覆盖这些模型的请求与校验。
func withUpcoming(t testing.TB) {
	saved := catalog.Models
	catalog.Models = append(append([]catalog.ModelPackage{}, saved...), catalog.Upcoming...)
	t.Cleanup(func() { catalog.Models = saved })
}
