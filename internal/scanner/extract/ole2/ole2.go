package ole2  
  
import (  
	"io"  
	"os"  
	"strings"  
	"unicode/utf16"  
  
	"github.com/richardlehane/mscfb"  
)  
  
// Extract best-effort lấy text từ OLE2 (.doc/.xls/.ppt):  
// mscfb -> đọc stream nội dung -> giữ chuỗi UTF-16LE printable.  
// Text < minTextLen -> trả "" (caller đẩy vào deep queue).  
func Extract(path string, minTextLen int) (string, error) {  
	f, err := os.Open(path)  
	if err != nil {  
		return "", err  
	}  
	defer f.Close()  
  
	doc, err := mscfb.New(f)  
	if err != nil {  
		return "", err  
	}  
  
	var sb strings.Builder  
	for {  
		entry, err := doc.Next()  
		if err == io.EOF {  
			break  
		}  
		if err != nil {  
			return sb.String(), err  
		}  
		if entry.Name != "WordDocument" && entry.Name != "Workbook" && entry.Name != "PowerPoint Document" {  
			continue  
		}  
		data, err := io.ReadAll(entry)  
		if err != nil {  
			continue  
		}  
		sb.WriteString(utf16Strings(data))  
		sb.WriteByte('\n')  
	}  
	text := sb.String()  
	if len(strings.TrimSpace(text)) < minTextLen {  
		return "", nil  
	}  
	return text, nil  
}  
  
// utf16Strings trích các chuỗi UTF-16LE printable (>=4 ký tự) từ binary stream.  
func utf16Strings(data []byte) string {  
	var sb strings.Builder  
	var run []uint16  
	flush := func() {  
		if len(run) >= 4 {  
			sb.WriteString(string(utf16.Decode(run)))  
			sb.WriteByte(' ')  
		}  
		run = run[:0]  
	}  
	for i := 0; i+1 < len(data); i += 2 {  
		c := uint16(data[i]) | uint16(data[i+1])<<8  
		if c >= 0x20 && c != 0xFFFE && c != 0xFFFF {  
			run = append(run, c)  
		} else {  
			flush()  
		}  
	}  
	flush()  
	return sb.String()  
}  
