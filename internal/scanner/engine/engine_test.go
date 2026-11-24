package engine  
  
import (  
	"context"  
	"os"  
	"path/filepath"  
	"testing"  
  
	"usb-secret-scanner/internal/platform/config"  
	"usb-secret-scanner/internal/scanner/rules"  
)  
  
func testCfg() *config.Config {  
	return &config.Config{  
		Scan: config.ScanConfig{  
			Mode:        "audit",  
			Extensions:  []string{"docx"},  
			Workers:     2,  
			IncludeTemp: true,  
		},  
		Deep:  config.DeepConfig{MinTextLen: 5},  
		Rules: config.RulesConfig{MinScore: 15},  
	}  
}  
  
var embed = map[string][]byte{  
	"default.json": []byte(`{"name":"d","rules":[  
		{"id":"r1","pattern":"TUYỆT\\s*MẬT","is_regex":true,"type":"text","score":40,"case":"TUYET_MAT"}  
	]}`),  
}  
  
func TestVerdict(t *testing.T) {  
	if Verdict(nil) != "SACH" {  
		t.Fatal("empty -> SACH")  
	}  
	if Verdict([]Finding{{Case: "NGHI_NGO"}}) != "NGHI_NGO" {  
		t.Fatal("chỉ nghi ngờ -> NGHI_NGO")  
	}  
	if Verdict([]Finding{{Case: "TUYET_MAT"}}) != "VI_PHAM" {  
		t.Fatal("có case -> VI_PHAM")  
	}  
}  
  
func TestRunCancel(t *testing.T) {  
	lib, err := rules.Load("/nonexistent", embed, "ALL")  
	if err != nil {  
		t.Fatal(err)  
	}  
	e := New(testCfg(), lib)  
	dir := t.TempDir()  
	var files []string  
	for i := 0; i < 10; i++ {  
		p := filepath.Join(dir, "f"+string(rune('a'+i))+".docx")  
		os.WriteFile(p, []byte("x"), 0o644)  
		files = append(files, p)  
	}  
	fis, _ := e.Collect([]string{dir}, nil)  
	ctx, cancel := context.WithCancel(context.Background())  
	cancel() // cancel ngay  
	e.Run(ctx, fis, nil)  
	if e.Progress().Scanned > e.total {  
		t.Fatal("scanned vượt total")  
	}  
}  
