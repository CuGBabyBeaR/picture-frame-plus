package config_test

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
)

// The UI language must be usable without any config file at all: default "auto"
// keeps the frame working out of the box for every language.
func TestLoadDefaultUILanguageIsAuto(t *testing.T) {
	cfg, err := config.Load(write(t, t.TempDir(), "config.toml", ""), "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.UI.Language != config.LanguageAuto {
		t.Fatalf("ui.language = %q, want %q", cfg.UI.Language, config.LanguageAuto)
	}
}

func TestLoadUILanguageTrimsAndKeepsKnownTag(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "config.toml", "[ui]\nlanguage = \"  zh-CN  \"\n")

	cfg, err := config.Load(path, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.UI.Language != config.LanguageZhCN {
		t.Fatalf("ui.language = %q, want %q", cfg.UI.Language, config.LanguageZhCN)
	}
}

// An explicitly empty value must fall back to auto rather than failing startup.
func TestLoadEmptyUILanguageBecomesAuto(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "config.toml", "[ui]\nlanguage = \"\"\n")

	cfg, err := config.Load(path, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.UI.Language != config.LanguageAuto {
		t.Fatalf("ui.language = %q, want %q", cfg.UI.Language, config.LanguageAuto)
	}
}

// A language we ship no dictionary for is a typo, not a runtime fallback: it must
// fail loudly at validation time.
func TestLoadRejectsUnknownUILanguage(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "config.toml", "[ui]\nlanguage = \"fr\"\n")

	cfg, err := config.Load(path, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate accepted an unsupported ui.language")
	}
}

func TestLanguagesMatchesShippedDictionaries(t *testing.T) {
	got := config.Languages()
	want := []string{config.LanguageAuto, config.LanguageEn, config.LanguageZhCN}
	if len(got) != len(want) {
		t.Fatalf("Languages() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Languages() = %v, want %v", got, want)
		}
	}
}
