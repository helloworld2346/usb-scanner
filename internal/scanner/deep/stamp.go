package deep  
  
import (  
	"image"  
	"image/color"  
	"image/png"  
	"os"  
)  
  
// FindStampRegions tìm vùng có dấu: mực bão hòa đỏ/xanh/tím +  
// edge-density cho bản trắng đen. Trả list bounding box (đã loại strip).  
func FindStampRegions(img image.Image) []image.Rectangle {  
	b := img.Bounds()  
	const cell = 64 // chia lưới 64px, đánh dấu cell có mực màu/edge dày  
	cols := (b.Dx() + cell - 1) / cell  
	rows := (b.Dy() + cell - 1) / cell  
	mark := make([]bool, cols*rows)  
  
	for y := b.Min.Y; y < b.Max.Y; y += 2 {  
		for x := b.Min.X; x < b.Max.X; x += 2 {  
			if isStampPixel(img.At(x, y)) {  
				cx, cy := (x-b.Min.X)/cell, (y-b.Min.Y)/cell  
				mark[cy*cols+cx] = true  
			}  
		}  
	}  
  
	var regs []image.Rectangle  
	for cy := 0; cy < rows; cy++ {  
		for cx := 0; cx < cols; cx++ {  
			if !mark[cy*cols+cx] {  
				continue  
			}  
			r := image.Rect(  
				b.Min.X+cx*cell, b.Min.Y+cy*cell,  
				min(b.Min.X+(cx+1)*cell, b.Max.X),  
				min(b.Min.Y+(cy+1)*cell, b.Max.Y),  
			)  
			// bỏ cell nằm trong strip header/footer  
			if r.Max.Y <= b.Min.Y+b.Dy()*15/100 || r.Min.Y >= b.Min.Y+b.Dy()*90/100 {  
				continue  
			}  
			regs = append(regs, r)  
		}  
	}  
	return mergeRects(regs)  
}  
  
// isStampPixel: đỏ/xanh/tím bão hòa (dấu mực) hoặc đen đậm (edge bản trắng đen).  
func isStampPixel(c color.Color) bool {  
	r, g, bl, _ := c.RGBA()  
	r8, g8, b8 := r>>8, g>>8, bl>>8  
	maxc := max3(r8, g8, b8)  
	minc := min3(r8, g8, b8)  
	// chỉ màu bão hòa (dấu mực đỏ/xanh/tím) — bỏ nhánh đen đậm  
	// vì nó match cả text thường -> region = cả trang  
	return maxc-minc > 80 && maxc > 120  
}  
  
// mergeRects gom các cell chạm/cạnh nhau thành region lớn.  
func mergeRects(regs []image.Rectangle) []image.Rectangle {  
	merged := true  
	for merged && len(regs) > 1 {  
		merged = false  
		out := regs[:0]  
		used := make([]bool, len(regs))  
		for i := 0; i < len(regs); i++ {  
			if used[i] {  
				continue  
			}  
			r := regs[i]  
			for j := i + 1; j < len(regs); j++ {  
				if used[j] {  
					continue  
				}  
				if touch(r, regs[j]) {  
					r = r.Union(regs[j])  
					used[j] = true  
					merged = true  
				}  
			}  
			used[i] = true  
			out = append(out, r)  
		}  
		regs = out  
	}  
	return regs  
}  
  
// touch: 2 rect giao nhau hoặc cạnh nhau (mở rộng 8px chống tách cell).  
func touch(a, b image.Rectangle) bool {  
	a = a.Inset(-8)  
	return a.Overlaps(b)  
}  
  
func saveCrop(img image.Image, y0, y1 int, path string) error {  
	b := img.Bounds()  
	return saveRegion(img, image.Rect(b.Min.X, b.Min.Y+y0, b.Max.X, b.Min.Y+y1), path)  
}  
  
func saveRegion(img image.Image, r image.Rectangle, path string) error {  
	sub := image.NewRGBA(r)  
	for y := r.Min.Y; y < r.Max.Y; y++ {  
		for x := r.Min.X; x < r.Max.X; x++ {  
			sub.Set(x, y, img.At(x, y))  
		}  
	}  
	f, err := os.Create(path)  
	if err != nil {  
		return err  
	}  
	defer f.Close()  
	return png.Encode(f, sub)  
}  
  
func min(a, b int) int {  
	if a < b {  
		return a  
	}  
	return b  
}  
func max3(a, b, c uint32) uint32 {  
	m := a  
	if b > m {  
		m = b  
	}  
	if c > m {  
		m = c  
	}  
	return m  
}  
func min3(a, b, c uint32) uint32 {  
	m := a  
	if b < m {  
		m = b  
	}  
	if c < m {  
		m = c  
	}  
	return m  
}  
