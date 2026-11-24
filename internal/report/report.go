package report  
  
import (  
	"encoding/csv"  
	"encoding/json"  
	"fmt"  
	"os"  
	"path/filepath"  
	"sort"  
	"time"  
  
	"github.com/xuri/excelize/v2"  
  
	"usb-secret-scanner/internal/scanner/engine"  
)  
  
var header = []string{"path", "case", "marker_type", "score", "matched_rules", "sha256"}  
  
// Write xuất scan_report_<timestamp>.<format> vào outDir (đã resolve theo exeDir).  
// mode "audit" -> thêm verdict; "inventory" -> thêm group theo thư mục.  
func Write(outDir, format, mode string, findings []engine.Finding) (string, error) {  
	os.MkdirAll(outDir, 0o755)  
	name := fmt.Sprintf("scan_report_%s.%s", time.Now().Format("20060102_150405"), format)  
	path := filepath.Join(outDir, name)  
	switch format {  
	case "csv":  
		return path, writeCSV(path, findings)  
	case "json":  
		return path, writeJSON(path, findings, mode)  
	default:  
		return path, writeXLSX(path, findings, mode)  
	}  
}  
  
func rows(findings []engine.Finding) [][]string {  
	out := [][]string{header}  
	for _, f := range findings {  
		out = append(out, []string{f.Path, f.Case, f.MarkerType,  
			fmt.Sprint(f.Score), f.MatchedRules, f.SHA256})  
	}  
	return out  
}  
  
func writeCSV(path string, findings []engine.Finding) error {  
	f, err := os.Create(path)  
	if err != nil {  
		return err  
	}  
	defer f.Close()  
	return csv.NewWriter(f).WriteAll(rows(findings))  
}  
  
func writeJSON(path string, findings []engine.Finding, mode string) error {  
	payload := map[string]any{"findings": findings}  
	if mode == "audit" {  
		payload["verdict"] = engine.Verdict(findings)  
	}  
	data, err := json.MarshalIndent(payload, "", "  ")  
	if err != nil {  
		return err  
	}  
	return os.WriteFile(path, data, 0o644)  
}  
  
func writeXLSX(path string, findings []engine.Finding, mode string) error {  
	f := excelize.NewFile()  
	defer f.Close()  
	sh := f.GetSheetName(0)  
	for i, row := range rows(findings) {  
		for j, v := range row {  
			cell, _ := excelize.CoordinatesToCellName(j+1, i+1)  
			f.SetCellValue(sh, cell, v)  
		}  
	}  
	// sheet Summary theo case  
	f.NewSheet("Summary")  
	count := map[string]int{}  
	for _, fi := range findings {  
		count[fi.Case]++  
	}  
	f.SetCellValue("Summary", "A1", "case")  
	f.SetCellValue("Summary", "B1", "count")  
	keys := make([]string, 0, len(count))  
	for k := range count {  
		keys = append(keys, k)  
	}  
	sort.Strings(keys)  
	for i, k := range keys {  
		f.SetCellValue("Summary", fmt.Sprintf("A%d", i+2), k)  
		f.SetCellValue("Summary", fmt.Sprintf("B%d", i+2), count[k])  
	}  
	if mode == "audit" {  
		f.SetCellValue("Summary", "D1", "verdict")  
		f.SetCellValue("Summary", "D2", engine.Verdict(findings))  
	}  
	return f.SaveAs(path)  
}  
