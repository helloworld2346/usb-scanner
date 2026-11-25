package logger  
  
import (  
	"log/slog"  
	"os"  
	"path/filepath"  
)  
  
// Init cài slog JSON handler ghi vào exeDir/scanner/scan.log.  
// Spec §7: chỉ log path + error code, không log nội dung file.  
// Trả file để caller đóng khi thoát (hoặc để mở suốt vòng đời app).  
func Init(exeDir string) (*os.File, error) {  
	dir := filepath.Join(exeDir, "scanner")  
	if err := os.MkdirAll(dir, 0o755); err != nil {  
		return nil, err  
	}  
	f, err := os.OpenFile(filepath.Join(dir, "scan.log"),  
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)  
	if err != nil {  
		return nil, err  
	}  
	slog.SetDefault(slog.New(slog.NewJSONHandler(f, &slog.HandlerOptions{  
		Level: slog.LevelInfo,  
	})))  
	return f, nil  
}  