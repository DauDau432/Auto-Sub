package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"video-translator-pro/config"
	"video-translator-pro/resources"
)

// ResourceInfo là một tài nguyên kèm trạng thái, gửi cho giao diện
type ResourceInfo struct {
	resources.Item
	Installed bool `json:"installed"`
	InUse     bool `json:"in_use"` // bản whisper / model đang được dùng
}

func dataDir() string {
	dir, err := config.DataDir()
	if err != nil {
		return ""
	}
	return dir
}

// GetDataDir trả về thư mục chứa cấu hình, công cụ và model
func (a *App) GetDataDir() string {
	return dataDir()
}

// OpenDataDir mở thư mục dữ liệu trong Explorer
func (a *App) OpenDataDir() {
	if dir := dataDir(); dir != "" {
		newCmd("explorer", dir).Start()
	}
}

// ListResources trả về danh sách công cụ/model và trạng thái đã tải hay chưa
func (a *App) ListResources() []ResourceInfo {
	base := dataDir()
	whisper, _ := activeWhisper(base)
	model := a.modelItem()
	local := a.GetConfig().TranslateEngine == "local"
	llm := a.llmModelItem()
	list := make([]ResourceInfo, 0, len(resources.Catalog))
	for _, it := range resources.Catalog {
		installed := resources.Installed(base, it)
		inUse := installed && (it.ID == whisper.ID || it.ID == model.ID || it.Group == resources.GroupFFmpeg ||
			local && (it.Group == resources.GroupLLM || it.ID == llm.ID))
		list = append(list, ResourceInfo{Item: it, Installed: installed, InUse: inUse})
	}
	return list
}

// DownloadResource tải một tài nguyên ở nền. Tiến độ gửi qua sự kiện
// "resource:progress" {id, done, total}; kết thúc gửi "resource:done" {id, error}.
func (a *App) DownloadResource(id string) {
	it, ok := resources.Get(id)
	if !ok {
		runtime.EventsEmit(a.ctx, "resource:done", map[string]string{"id": id, "error": "Không có tài nguyên " + id})
		return
	}
	if !a.tryAcquire() {
		runtime.EventsEmit(a.ctx, "resource:done", map[string]string{"id": id, "error": "Đang có tác vụ khác chạy, vui lòng đợi."})
		return
	}
	go func() {
		defer a.release()
		a.download(it)
	}()
}

// DownloadResources tải lần lượt nhiều tài nguyên ở nền (bỏ qua cái đã có), dừng ở lỗi đầu tiên.
// Mỗi cái gửi "resource:progress"/"resource:done"; xong cả lượt gửi "resource:batch-done".
func (a *App) DownloadResources(ids []string) error {
	items := make([]resources.Item, 0, len(ids))
	for _, id := range ids {
		it, ok := resources.Get(id)
		if !ok {
			return fmt.Errorf("không có tài nguyên %s", id)
		}
		items = append(items, it)
	}
	if !a.tryAcquire() {
		return fmt.Errorf("đang có tác vụ khác chạy, vui lòng đợi")
	}
	go func() {
		defer a.release()
		defer runtime.EventsEmit(a.ctx, "resource:batch-done")
		base := dataDir()
		for _, it := range items {
			if resources.Installed(base, it) {
				continue
			}
			if err := a.download(it); err != nil {
				return
			}
		}
	}()
	return nil
}

// CancelDownload hủy lượt tải đang chạy (nếu có)
func (a *App) CancelDownload() {
	a.mu.Lock()
	cancel := a.dlCancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// DeleteResource xóa một tài nguyên đã tải
func (a *App) DeleteResource(id string) error {
	it, ok := resources.Get(id)
	if !ok {
		return fmt.Errorf("không có tài nguyên %s", id)
	}
	if !a.tryAcquire() {
		return fmt.Errorf("đang có tác vụ khác chạy, vui lòng đợi")
	}
	defer a.release()
	if it.Group == resources.GroupLLM || it.Group == resources.GroupLLMModel {
		a.stopLLM() // llama-server đang mở file thì Windows không cho xóa
	}
	if err := resources.Remove(dataDir(), it); err != nil {
		return err
	}
	a.applyToolPaths()
	return nil
}

// download tải một tài nguyên (gọi khi đã giữ cờ chạy), ghi log theo từng 10%.
// Kết thúc luôn gửi sự kiện "resource:done" để giao diện cập nhật.
func (a *App) download(it resources.Item) (err error) {
	defer func() {
		errMsg := ""
		if err != nil {
			errMsg = err.Error()
		}
		runtime.EventsEmit(a.ctx, "resource:done", map[string]string{"id": it.ID, "error": errMsg})
	}()
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.dlCancel = cancel
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dlCancel = nil
		a.mu.Unlock()
		cancel()
	}()

	a.emitLog("step", fmt.Sprintf("Đang tải %s (~%d MB)", it.Name, it.SizeMB))
	lastTenth := int64(-1)
	err = resources.Download(ctx, dataDir(), it, func(done, total int64) {
		runtime.EventsEmit(a.ctx, "resource:progress", map[string]interface{}{"id": it.ID, "done": done, "total": total})
		if total > 0 {
			if tenth := done * 10 / total; tenth > lastTenth {
				lastTenth = tenth
				a.emitLog("info", fmt.Sprintf("Đã tải %s: %d%%", it.Name, tenth*10))
			}
		}
	})
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("đã hủy tải %s", it.Name)
		}
		return fmt.Errorf("lỗi tải %s: %w", it.Name, err)
	}
	a.emitLog("success", "Đã tải xong "+it.Name)
	a.applyToolPaths()
	return nil
}

// ensureTools tải các công cụ còn thiếu trước khi chạy (gọi khi đã giữ cờ chạy).
// needWhisper: bước 1 cần thêm whisper và model.
func (a *App) ensureTools(needWhisper bool) error {
	base := dataDir()
	var missing []resources.Item
	if ff, _ := resources.Get("ffmpeg"); !resources.Installed(base, ff) {
		missing = append(missing, ff)
	}
	if needWhisper {
		if _, ok := activeWhisper(base); !ok {
			id := "whisper-cpu"
			if hasNVIDIA() {
				id = "whisper-cuda"
			}
			w, _ := resources.Get(id)
			missing = append(missing, w)
		}
		if m := a.modelItem(); !resources.Installed(base, m) {
			missing = append(missing, m)
		}
	}
	if len(missing) > 0 {
		a.emitLog("info", "Lần đầu dùng nên cần tải công cụ còn thiếu, các lần sau không phải tải lại.")
	}
	for _, it := range missing {
		if err := a.download(it); err != nil {
			return err
		}
	}
	a.applyToolPaths()
	return nil
}

// applyToolPaths điền đường dẫn công cụ đã tải vào cấu hình đang dùng
func (a *App) applyToolPaths() {
	cfg := a.GetConfig()
	base := dataDir()
	cfg.FFmpegPath, cfg.FFprobePath, cfg.WhisperPath, cfg.WhisperModelPath = "", "", "", ""
	if ff, _ := resources.Get("ffmpeg"); resources.Installed(base, ff) {
		cfg.FFmpegPath = resources.Path(base, ff)
		cfg.FFprobePath = filepath.Join(filepath.Dir(cfg.FFmpegPath), "ffprobe.exe")
	}
	if w, ok := activeWhisper(base); ok {
		cfg.WhisperPath = resources.Path(base, w)
	}
	if m := a.modelItem(); resources.Installed(base, m) {
		cfg.WhisperModelPath = resources.Path(base, m)
	}
}

// activeWhisper chọn bản whisper đã tải: ưu tiên bản GPU
func activeWhisper(base string) (resources.Item, bool) {
	for _, id := range []string{"whisper-cuda", "whisper-cpu"} {
		if it, _ := resources.Get(id); resources.Installed(base, it) {
			return it, true
		}
	}
	return resources.Item{}, false
}

// modelItem là model Whisper đang chọn trong cấu hình (sai/trống thì dùng mặc định)
func (a *App) modelItem() resources.Item {
	if it, ok := resources.Get(a.GetConfig().WhisperModel); ok && it.Group == resources.GroupModel {
		return it
	}
	it, _ := resources.Get(resources.DefaultModel)
	return it
}

// hasNVIDIA cho biết máy có card NVIDIA với driver đã cài
func hasNVIDIA() bool {
	return newCmd("nvidia-smi", "-L").Run() == nil
}
