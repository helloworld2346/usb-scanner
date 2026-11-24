package rules  
  
import (  
	"testing"  
  
	"usb-secret-scanner/internal/scanner/cases"  
)  
  
var embed = map[string][]byte{  
	"default.json": []byte(`{"name":"default","rules":[  
		{"id":"r1","pattern":"TUYỆT\\s*MẬT","is_regex":true,"type":"text","case_sensitive":false,"score":40,"case":"TUYET_MAT"},  
		{"id":"r2","pattern":"TỐI\\s*MẬT","is_regex":true,"type":"text","case_sensitive":false,"score":30,"case":"TOI_MAT"},  
		{"id":"r3","pattern":"\\bMẬT\\b","is_regex":true,"type":"text","case_sensitive":false,"score":15,"case":"MAT"},  
		{"id":"r4","pattern":"TUYỆT\\s*MẬT","is_regex":true,"type":"stamp","case_sensitive":false,"score":40,"case":"TUYET_MAT","requires":"ocr"}  
	]}`),  
}  
  
func load(t *testing.T) *Library {  
	l, err := Load("/nonexistent", embed, "ALL")  
	if err != nil {  
		t.Fatal(err)  
	}  
	return l  
}  
  
func TestTextMatch(t *testing.T) {  
	res := load(t).Match("TÀI LIỆU TUYỆT MẬT", SrcText, 15, 20)  
	if res.MaxCase != cases.TUYET_MAT || res.Score < 40 {  
		t.Fatalf("got %+v", res)  
	}  
}  
  
func TestStampRequiresOCR(t *testing.T) {  
	// r4 requires ocr -> không match ở phase 1  
	res := load(t).Match("TUYỆT MẬT", SrcText, 15, 20)  
	for _, id := range res.MatchedIDs {  
		if id == "r4" {  
			t.Fatal("rule requires=ocr chạy ở phase 1")  
		}  
	}  
}  
  
func TestStampOnlyStripRegion(t *testing.T) {  
	l := load(t)  
	res := l.Match("TUYỆT MẬT", SrcBody, 15, 20)  
	for _, id := range res.MatchedIDs {  
		if id == "r4" {  
			t.Fatal("rule stamp match ở body")  
		}  
	}  
	res = l.Match("TUYỆT MẬT", SrcStrip, 15, 20)  
	found := false  
	for _, id := range res.MatchedIDs {  
		if id == "r4" {  
			found = true  
		}  
	}  
	if !found || res.MarkerType != "stamp" {  
		t.Fatalf("stamp rule không match ở strip: %+v", res)  
	}  
}  
  
func TestHeaderBoost(t *testing.T) {  
	l := load(t)  
	plain := l.Match("TỐI MẬT", SrcBody, 15, 0)  
	boosted := l.Match("TỐI MẬT", SrcStrip, 15, 20)  
	if boosted.Score-plain.Score != 20 {  
		t.Fatalf("header_boost sai: %d vs %d", boosted.Score, plain.Score)  
	}  
}  
  
func TestCaseFilter(t *testing.T) {  
	l, err := Load("/nonexistent", embed, "MAT")  
	if err != nil {  
		t.Fatal(err)  
	}  
	res := l.Match("TUYỆT MẬT", SrcText, 15, 0)  
	if res.MaxCase != cases.MAT {  
		t.Fatalf("case filter MAT vẫn match rule cao hơn: %+v", res)  
	}  
}  
