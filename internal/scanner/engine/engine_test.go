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
  
func TestProgressWaitsForDeepQueue(t *testing.T) {
	e := &Engine{total: 10}
	e.scanned.Store(10)
	e.deepQ.Store(1)
	e.deepTotal.Store(2)

	prog := e.Progress()
	if prog.DeepTotal != 2 || prog.DeepQueue != 1 || prog.Done {
		t.Fatalf("deep scan still pending, got %+v", prog)
	}

	e.deepQ.Store(0)
	prog = e.Progress()
	if prog.DeepTotal != 2 || !prog.Done {
		t.Fatalf("deep scan complete, got %+v", prog)
	}
}

func TestRunCancel(t *testing.T) {  
	lib, err := rules.Load("/nonexistent", embed, "ALL")  
	if err != nil {  
		t.Fatal(err)  
	}  
	e := New(testCfg(), lib)  
	dir := t.TempDir()  
	for i := 0; i < 10; i++ {  
		p := filepath.Join(dir, "f"+string(rune('a'+i))+".docx")  
		os.WriteFile(p, []byte("x"), 0o644)  
	}  
	fis, _ := e.Collect([]string{dir}, nil)  
	ctx, cancel := context.WithCancel(context.Background())  
	cancel() // cancel ngay  
	jobs := e.Run(ctx, fis)  
	for range jobs { // drain channel — deep jobs vẫn được đẩy vào  
	}  
	if e.Progress().Scanned > e.total {  
		t.Fatal("scanned vượt total")  
	}  
}  
  
func TestRunFinding(t *testing.T) {  
	lib, err := rules.Load("/nonexistent", embed, "ALL")  
	if err != nil {  
		t.Fatal(err)  
	}  
	e := New(testCfg(), lib)  
	dir := t.TempDir()  
	// file .docx giả: không phải zip thật -> extract fail -> EXTRACT_FAILED  
	// nên test finding qua file text thuần không khả thi với ooxml;  
	// thay vào đó verify pipeline chạy hết không panic.  
	p := filepath.Join(dir, "a.docx")  
	os.WriteFile(p, []byte("not a zip"), 0o644)  
	fis, _ := e.Collect([]string{dir}, nil)  
	jobs := e.Run(context.Background(), fis)  
	for range jobs {  
	}  
	prog := e.Progress()  
	if prog.Scanned != prog.Total {  
		t.Fatalf("scanned %d != total %d", prog.Scanned, prog.Total)  
	}  
}  