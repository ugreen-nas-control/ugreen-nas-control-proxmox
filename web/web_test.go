package web

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestEmbeddedFiles(t *testing.T) {
	for _, f := range []string{"index.html", "app.js", "case-extra.js", "style.css", "logo.svg", "widget.html", "widget.js", "i18n/i18n.js", "i18n/en.js", "i18n/es.js", "i18n/fr.js", "i18n/it.js", "i18n/nl.js", "i18n/zh.js", "vendor/plugin.css", "vendor/plugin-ui.js"} {
		if b, err := Files.ReadFile(f); err != nil || len(b) < 100 {
			t.Errorf("%s must be embedded: %v", f, err)
		}
	}
}

func TestVendoredFilesNameTheirOrigin(t *testing.T) {
	for _, f := range []string{"vendor/plugin.css", "vendor/plugin-ui.js"} {
		b, _ := Files.ReadFile(f)
		if head := string(b[:120]); !contains(head, "Vendored from https://github.com/ugreen-nas-control/ugreen-nas-control at ") {
			t.Errorf("%s must start with its origin and commit: %q", f, head)
		}
	}
}

func dictionary(t *testing.T, lang string) map[string]string {
	t.Helper()
	b, err := Files.ReadFile("i18n/" + lang + ".js")
	if err != nil {
		t.Fatal(err)
	}
	_, obj, ok := strings.Cut(string(b), "window.UncDict."+lang+" = ")
	d := map[string]string{}
	if !ok || json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(obj), ";")), &d) != nil {
		t.Fatalf("i18n/%s.js must assign a JSON object to window.UncDict.%s", lang, lang)
	}
	return d
}

func TestDictionaries(t *testing.T) {
	placeholder := regexp.MustCompile(`\{\d+\}`)
	slots := func(s string) string {
		p := placeholder.FindAllString(s, -1)
		sort.Strings(p)
		return strings.Join(p, "")
	}
	loader, _ := Files.ReadFile("i18n/i18n.js")
	list := regexp.MustCompile(`const LANGS = \{([^}]*)\}`).FindSubmatch(loader)
	if list == nil {
		t.Fatal("i18n.js must list its languages in LANGS")
	}
	for _, m := range regexp.MustCompile(`(\w+):`).FindAllStringSubmatch(string(list[1]), -1) {
		lang := m[1]
		if lang == "de" { // the language of the source
			continue
		}
		d := dictionary(t, lang)
		for de := range dictionary(t, "en") { // English holds every text; the others must too
			if _, ok := d[de]; !ok {
				t.Errorf("%s: no translation for %q", lang, de)
			}
		}
		for de, to := range d {
			if to == "" || slots(de) != slots(to) {
				t.Errorf("%s: %q => %q must keep the placeholders", lang, de, to)
			}
		}
		for _, page := range []string{"index.html", "widget.html"} {
			b, _ := Files.ReadFile(page)
			dict, load := strings.Index(string(b), "i18n/"+lang+".js"), strings.Index(string(b), "i18n/i18n.js")
			if dict < 0 || dict > load {
				t.Errorf("%s must load i18n/%s.js before i18n/i18n.js", page, lang)
			}
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
