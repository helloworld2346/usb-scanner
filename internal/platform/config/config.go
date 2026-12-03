package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v6"
	"gopkg.in/yaml.v3"
)

type ScanConfig struct {
	Mode          string   `yaml:"mode" env:"SCAN_MODE"`
	Extensions    []string `yaml:"extensions" env:"SCAN_EXTENSIONS" envSeparator:","`
	IncludeHidden bool     `yaml:"include_hidden" env:"SCAN_INCLUDE_HIDDEN"`
	IncludeTemp   bool     `yaml:"include_temp" env:"SCAN_INCLUDE_TEMP"`
	MaxFileSizeMB int64    `yaml:"max_file_size_mb" env:"SCAN_MAX_FILE_SIZE_MB"`
	Workers       int      `yaml:"workers" env:"SCAN_WORKERS"`
	Whitelist     []string `yaml:"whitelist"`
	SkipPaths     []string `yaml:"skip_paths"`
	ScanScope     string   `yaml:"scan_scope" env:"SCAN_SCOPE"`
	HeaderBoost   int      `yaml:"header_boost" env:"SCAN_HEADER_BOOST"`
}

type DeepConfig struct {
	TimeoutSec  int `yaml:"timeout_sec" env:"SCAN_DEEP_TIMEOUT_SEC"`
	MaxPages    int `yaml:"max_pages" env:"SCAN_DEEP_MAX_PAGES"`
	MaxRenderMP int `yaml:"max_render_mp" env:"SCAN_DEEP_MAX_RENDER_MP"`
	MinTextLen  int `yaml:"min_text_len" env:"SCAN_DEEP_MIN_TEXT_LEN"`
}

type RulesConfig struct {
	Dir      string `yaml:"dir" env:"SCAN_RULES_DIR"`
	MinScore int    `yaml:"min_score" env:"SCAN_RULES_MIN_SCORE"`
	Case     string `yaml:"case" env:"SCAN_RULES_CASE"`
}

type ReportConfig struct {
	Format    string `yaml:"format" env:"SCAN_REPORT_FORMAT"`
	OutputDir string `yaml:"output_dir" env:"SCAN_REPORT_OUTPUT_DIR"`
}

type Config struct {
	Scan   ScanConfig   `yaml:"scan"`
	Deep   DeepConfig   `yaml:"deep"`
	Rules  RulesConfig  `yaml:"rules"`
	Report ReportConfig `yaml:"report"`

	ExeDir string `yaml:"-"` // thư mục chứa exe — mọi path tương đối resolve theo đây
}

func OutputDir(exeDir, configured string) string {
	dir := configured
	if dir == "" {
		dir = filepath.Join(exeDir, "scanner")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(exeDir, dir)
	}
	// nếu path tồn tại nhưng là file (binary scanner trên macOS) -> đổi tên
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		dir = dir + "_out"
	}
	return dir
}

// ExeDirPath trả thư mục chứa binary đang chạy.
func ExeDirPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Clean(exe)), nil
}

// Load đọc yaml rồi apply env SCAN_* override; resolve path tương đối theo exeDir.
func Load(path string) (*Config, error) {
	cfg := &Config{}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("env override: %w", err)
	}

	exeDir, err := ExeDirPath()
	if err != nil {
		return nil, err
	}
	cfg.ExeDir = exeDir

	cfg.Rules.Dir = cfg.resolve(cfg.Rules.Dir)
	cfg.Report.OutputDir = cfg.resolve(cfg.Report.OutputDir)
	for i, p := range cfg.Scan.Whitelist {
		cfg.Scan.Whitelist[i] = cfg.resolve(p)
	}
	for i, p := range cfg.Scan.SkipPaths {
		cfg.Scan.SkipPaths[i] = cfg.resolve(p)
	}
	return cfg, nil
}

func (c *Config) resolve(p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.ExeDir, p)
}

// MinScore effective: >0 dùng trực tiếp; 0 -> audit=15, inventory=30.
func (c *Config) MinScore() int {
	if c.Rules.MinScore > 0 {
		return c.Rules.MinScore
	}
	if c.Scan.Mode == "inventory" {
		return 30
	}
	return 15
}

// Parse giống Load nhưng đọc từ []byte thay vì file.
func Parse(data []byte) (*Config, error) {
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	exe, _ := os.Executable()
	cfg.ExeDir = filepath.Dir(exe)
	return cfg, nil
}
