package cases  
  
import "testing"  
  
func TestOrdering(t *testing.T) {  
	if !(MAT < TOI_MAT && TOI_MAT < TUYET_MAT) {  
		t.Fatal("case ordering sai")  
	}  
}  
  
func TestParse(t *testing.T) {  
	if c, ok := Parse("tuyet_mat"); !ok || c != TUYET_MAT {  
		t.Fatal("parse TUYET_MAT fail")  
	}  
	if _, ok := Parse("ALL"); ok {  
		t.Fatal("ALL không phải case hợp lệ")  
	}  
}  
