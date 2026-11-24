package cases  
  
import "strings"  
  
// Case mức độ mật: MAT < TOI_MAT < TUYET_MAT (iota — so sánh bằng >).  
type Case int  
  
const (  
	MAT Case = iota  
	TOI_MAT  
	TUYET_MAT  
)  
  
// ALL dùng cho config rules.case — nạp mọi rule.  
const ALL = "ALL"  
  
func (c Case) String() string {  
	switch c {  
	case MAT:  
		return "MAT"  
	case TOI_MAT:  
		return "TOI_MAT"  
	case TUYET_MAT:  
		return "TUYET_MAT"  
	}  
	return "UNKNOWN"  
}  
  
// Parse chuyển string -> Case. Trả (case, true) hoặc (MAT, false) nếu ALL/không hợp lệ.  
func Parse(s string) (Case, bool) {  
	switch strings.ToUpper(strings.TrimSpace(s)) {  
	case "MAT":  
		return MAT, true  
	case "TOI_MAT":  
		return TOI_MAT, true  
	case "TUYET_MAT":  
		return TUYET_MAT, true  
	}  
	return MAT, false  
}  
