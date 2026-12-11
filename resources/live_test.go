//go:build live

package resources

import (
	"context"
	"os"
	"os/exec"
	"testing"
)

// go test -tags live ./resources -run TestLive -v  (tải thật từ mạng)
func TestLive(t *testing.T) {
	base := os.Getenv("LIVE_BASE")
	if base == "" {
		t.Skip("LIVE_BASE trống")
	}
	for _, id := range []string{"whisper-cpu", "ffmpeg", "tiny"} {
		it, _ := Get(id)
		if err := Download(context.Background(), base, it, nil); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		t.Logf("%s -> %s", id, Path(base, it))
	}
	w, _ := Get("whisper-cpu")
	out, err := exec.Command(Path(base, w), "--help").CombinedOutput()
	if err != nil {
		t.Fatalf("whisper-cli không chạy: %v %s", err, out[:min(len(out), 300)])
	}
	f, _ := Get("ffmpeg")
	if out, err := exec.Command(Path(base, f), "-version").CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg không chạy: %v %s", err, out)
	}
}
