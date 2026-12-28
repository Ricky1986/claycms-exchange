package handlers

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// snapshotDir 快照目录，相对进程工作目录（go run . 与 run.bat 下均为 cex-go/）。
const snapshotDir = "snapshots"

// fxSnapshot 快照文件的结构，只取校验与日志需要的字段。
type fxSnapshot struct {
	EndDate string `json:"end_date"`
	Rates   map[string]struct {
		CNY float64 `json:"CNY"`
	} `json:"rates"`
}

// parseFxSnapshot 校验快照内容必须是带 rates 的合法 JSON。
// 用于两处：写入前拦掉上游的伪 200（CDN 维护页、截断响应），读取时拒绝损坏文件。
// 光靠 json.Valid 不够 —— {} 与 {"rates":{}} 都能过，但都不可用。
func parseFxSnapshot(body []byte) (fxSnapshot, error) {
	var s fxSnapshot
	if err := json.Unmarshal(body, &s); err != nil {
		return s, err
	}
	if len(s.Rates) == 0 {
		return s, errors.New("不含汇率数据")
	}
	return s, nil
}

// loadFxSnapshot 读取快照文件，name 来自档位表而非请求参数。
func loadFxSnapshot(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(snapshotDir, name))
}

// saveFxSnapshot 把上游原始响应体覆盖写入快照文件，name 来自档位表而非请求参数。
// 先写同目录临时文件再改名：读取方不会看到半截 JSON，崩溃也不会留下半个正式文件。
func saveFxSnapshot(name string, body []byte) error {
	if err := os.MkdirAll(snapshotDir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(snapshotDir, "history_*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // 成功后为 no-op；各条失败路径自动清理

	if _, err := f.Write(body); err != nil {
		f.Close()
		return err
	}
	// CreateTemp 默认 0600，rename 会保留该权限；快照是给人或其他进程读的，放宽到 0644。
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		return err
	}
	// Windows 上必须先关闭再改名：Go 打开文件时不共享 FILE_SHARE_DELETE，
	// 自己持着句柄会让改名失败。这行不是卫生习惯，是必需。
	if err := f.Close(); err != nil {
		return err
	}
	return renameReplace(tmp, filepath.Join(snapshotDir, name))
}

// renameReplace 覆盖式改名。Windows 上目标文件若正被别的进程打开（未共享
// FILE_SHARE_DELETE，Go 自己的 os.ReadFile 就是如此），MoveFileEx 会拒绝覆盖并返回
// ERROR_ACCESS_DENIED；重试几次以熬过瞬时占用。POSIX 上首次即成功。
func renameReplace(oldpath, newpath string) error {
	var err error
	const attempts = 5
	for i := 0; i < attempts; i++ {
		if err = os.Rename(oldpath, newpath); err == nil {
			return nil
		}
		if i < attempts-1 { // 最后一次失败后不再空等
			time.Sleep(time.Duration(10*(i+1)) * time.Millisecond)
		}
	}
	return err
}
