package pipeline

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
)

// GetTempWorkspace creates and returns a temporary directory for processing.
// videoPath nên là đường dẫn đầy đủ để 2 video trùng tên không đụng workspace.
func GetTempWorkspace(videoPath string) (string, error) {
	tempDir := os.TempDir()
	sum := sha1.Sum([]byte(videoPath))
	suffix := hex.EncodeToString(sum[:6])
	workspace := filepath.Join(tempDir, "video_translator_pro_"+filepath.Base(videoPath)+"_"+suffix)
	err := os.MkdirAll(workspace, 0755)
	return workspace, err
}

// FileExists checks if a file exists and is not a directory
func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// CopyFile copies a file from src to dst
func CopyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, input, 0644)
}
