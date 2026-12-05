package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"usb-secret-scanner/internal/scanner/cases"
)

// Source nguồn text đưa vào match (spec §3.2).
type Source int

const (
	SrcText   Source = iota // text layer phase 1
	SrcStrip                // OCR strip header/footer
	SrcRegion               // OCR vùng FindStampRegions
	SrcBody                 // OCR body (scan_scope=full)
)

func (s Source) IsOCR() bool { return s != SrcText }

type Rule struct {
	ID            string   `json:"id"`
	Pattern       string   `json:"pattern"`
	IsRegex       bool     `json:"is_regex"`
	Type          string   `json:"type"` // "text" | "stamp"
	CaseSensitive bool     `json:"case_sensitive"`
	Score         int      `json:"score"`
	Case          string   `json:"case"`
	Requires      string   `json:"requires"` // "" | "ocr"
	Exclude       []string `json:"exclude,omitempty"`

	re        *regexp.Regexp
	excludeRe *regexp.Regexp
	matchRe   *regexp.Regexp
	cval      cases.Case
}

type ruleSetFile struct {
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
	Rules   []Rule `json:"rules"`
}

// Validate checks a rule before it is saved.
func Validate(r Rule) error {
	if r.ID == "" {
		return fmt.Errorf("id trống")
	}
	if r.Pattern == "" {
		return fmt.Errorf("pattern trống")
	}
	return r.compile()
}

// Library tập rule đã compile, precompute 1 lần trong engine.New().
type Library struct {
	byType  map[string][]*Rule // "text" | "stamp"
	patByID map[string]*Rule
}

// Load đọc mọi *.json trong dir; embedFS là bộ mặc định, file trên disk
// cùng tên override; deleted=true -> tombstone loại bỏ.
// caseFilter: "ALL" hoặc tên case — chỉ giữ rule case <= filter.
func Load(dir string, embedFS map[string][]byte, caseFilter string) (*Library, error) {
	sets := map[string]ruleSetFile{}
	for name, data := range embedFS {
		var rs ruleSetFile
		if err := json.Unmarshal(data, &rs); err != nil {
			return nil, fmt.Errorf("embed rules %s: %w", name, err)
		}
		sets[name] = rs
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var rs ruleSetFile
		if err := json.Unmarshal(data, &rs); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrInvalid, e.Name())
		}
		if rs.Deleted {
			delete(sets, e.Name())
			continue
		}
		sets[e.Name()] = rs // disk override cùng tên
	}

	maxCase := cases.TUYET_MAT
	if cf, ok := cases.Parse(caseFilter); ok {
		maxCase = cf
	}

	lib := &Library{byType: map[string][]*Rule{}, patByID: map[string]*Rule{}}
	for name, rs := range sets {
		for i := range rs.Rules {
			r := &rs.Rules[i]
			if err := r.compile(); err != nil {
				return nil, fmt.Errorf("%w: %s/%s: %v", ErrInvalid, name, r.ID, err)
			}
			if r.cval > maxCase {
				continue // case filter: chỉ load rule case <= X
			}
			t := r.Type
			if t == "" {
				t = "text"
			}
			lib.byType[t] = append(lib.byType[t], r)
			lib.patByID[r.ID] = r
		}
	}
	return lib, nil
}

func (r *Rule) compile() error {
	c, ok := cases.Parse(r.Case)
	if !ok {
		return fmt.Errorf("invalid case %q", r.Case)
	}
	r.cval = c
	pat := r.Pattern
	if r.IsRegex {
		if !r.CaseSensitive {
			pat = "(?i)" + pat
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return err
		}
		r.re = re
		r.matchRe = re
	} else {
		if !r.CaseSensitive {
			pat = "(?i)" + regexp.QuoteMeta(pat)
		} else {
			pat = regexp.QuoteMeta(pat)
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return err
		}
		r.matchRe = re
	}
	if len(r.Exclude) > 0 {
		parts := make([]string, 0, len(r.Exclude))
		for _, ex := range r.Exclude {
			parts = append(parts, regexp.QuoteMeta(ex))
		}
		pat := strings.Join(parts, "|")
		if !r.CaseSensitive {
			pat = "(?i)(" + pat + ")"
		} else {
			pat = "(" + pat + ")"
		}
		exRe, err := regexp.Compile(pat)
		if err != nil {
			return fmt.Errorf("rule %q bad exclude: %w", r.ID, err)
		}
		r.excludeRe = exRe
	}
	return nil
}

func (r *Rule) match(text string) bool {
	return r.matchRe != nil && r.matchRe.MatchString(text)
}

// Excluded reports whether text contains a false-positive keyword.
func (r *Rule) Excluded(text string) bool {
	return r.excludeRe != nil && r.excludeRe.MatchString(text)
}

func (r *Rule) matchingSnippets(text string) []string {
	if r.matchRe == nil {
		return nil
	}
	indices := r.matchRe.FindAllStringIndex(text, -1)
	runes := []rune(text)
	var snippets []string
	for _, index := range indices {
		start := utf8.RuneCountInString(text[:index[0]])
		end := utf8.RuneCountInString(text[:index[1]])
		windowStart := max(0, start-30)
		windowEnd := min(len(runes), end+30)
		snippet := string(runes[windowStart:windowEnd])
		if !r.Excluded(snippet) {
			snippets = append(snippets, snippet)
		}
	}
	return snippets
}

// MatchResult kết quả match trên 1 đoạn text.
type MatchResult struct {
	Score           int
	MaxCase         cases.Case
	MatchedIDs      []string
	MatchedPatterns []string
	Snippets        []string
	MarkerType      string // "text" | "stamp"
}

// Match chạy rule engine trên text thuộc nguồn src.
//   - rule type "stamp" chỉ match src Strip/Region.
//   - rule requires "ocr" chỉ chạy khi src.IsOCR().
//   - headerBoost cộng khi src == SrcStrip.
//   - early-exit khi đã TUYET_MAT và score >= minScore.
func (l *Library) Match(text string, src Source, minScore, headerBoost int) MatchResult {
	var res MatchResult
	res.MaxCase = cases.MAT

	patternByID := make(map[string]string)
	finalize := func() {
		sort.Strings(res.MatchedIDs)
		for _, id := range res.MatchedIDs {
			res.MatchedPatterns = append(res.MatchedPatterns, patternByID[id])
		}
	}
	try := func(r *Rule) bool {
		if r.Requires == "ocr" && !src.IsOCR() {
			return false
		}
		if !r.match(text) {
			return false
		}
		snippets := r.matchingSnippets(text)
		if len(snippets) == 0 {
			return false
		}
		res.Score += r.Score
		if src == SrcStrip {
			res.Score += headerBoost
		}
		if r.cval > res.MaxCase {
			res.MaxCase = r.cval
		}
		res.MatchedIDs = append(res.MatchedIDs, r.ID)
		patternByID[r.ID] = r.Pattern
		res.Snippets = append(res.Snippets, snippets...)
		return res.MaxCase == cases.TUYET_MAT && res.Score >= minScore
	}

	// stamp rules chỉ áp cho nguồn strip/region
	if src == SrcStrip || src == SrcRegion {
		for _, r := range l.byType["stamp"] {
			if try(r) {
				res.MarkerType = "stamp"
				finalize()
				return res
			}
		}
	}
	for _, r := range l.byType["text"] {
		if try(r) {
			res.MarkerType = "text"
			finalize()
			return res
		}
	}
	finalize()
	if res.MarkerType == "" {
		res.MarkerType = "text"
		for _, id := range res.MatchedIDs {
			if l.patByID[id].Type == "stamp" {
				res.MarkerType = "stamp"
				break
			}
		}
	}
	return res
}

func (l *Library) All() []Rule {
	out := make([]Rule, 0, len(l.patByID))
	for _, r := range l.patByID {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
