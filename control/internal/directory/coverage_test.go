package directory

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

// Check every real directory entry through the public search path. A match
// is evidence of discovery only. It must never authorize game traffic.
func TestReferenceCoverage(t *testing.T) {
	raw, err := os.ReadFile("../../registry/directory.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	var rows []Entry
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	type result struct {
		ID               string
		Windows, Android bool
	}
	report := struct {
		Revision, SHA256, Scope string
		Windows, Android, Both int
		Titles                 []result
	}{
		Revision: os.Getenv("GITHUB_SHA"),
		SHA256:   fmt.Sprintf("%x", sha256.Sum256(raw)),
		Scope:    "Reference metadata and discovery only. No commercial compatibility or traffic approval.",
	}
	for _, row := range rows {
		for platform, expected := range map[string]bool{"windows": row.Windows != "", "android": row.Android != ""} {
			for _, term := range []string{row.Game, row.Name, row.Persian, row.Alias} {
				if term == "" {
					continue
				}
				found := false
				for offset := 0; offset < len(rows); offset += 100 {
					page, err := d.Search(term, platform, offset, 100)
					if err != nil || page.Routable || page.Total > len(rows) {
						t.Fatalf("%s: invalid or routable %s page", row.Game, platform)
					}
					found = slices.Contains(page.Items, row)
					if found || offset+100 >= page.Total {
						break
					}
				}
				if found != expected {
					t.Fatalf("%s: incorrect %s discovery", row.Game, platform)
				}
			}
		}
		entry := result{row.Game, row.Windows != "", row.Android != ""}
		report.Titles = append(report.Titles, entry)
		if entry.Windows {
			report.Windows++
		}
		if entry.Android {
			report.Android++
		}
		if entry.Windows && entry.Android {
			report.Both++
		}
	}
	// Guard the reviewed reference baseline in ordinary tests too. These
	// minima do not imply any approved executable or commercial support.
	if len(report.Titles) < 500 || report.Windows < 415 || report.Android < 89 || report.Both < 4 ||
		report.Windows+report.Android-report.Both != len(report.Titles) {
		t.Fatalf("reference coverage regressed: titles=%d windows=%d android=%d shared=%d",
			len(report.Titles), report.Windows, report.Android, report.Both)
	}
	if os.Getenv("RX_CATALOG_REPORT") != "1" {
		return
	}
	payload, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("catalog-coverage.json", payload, 0600); err != nil {
		t.Fatal(err)
	}
	summary := fmt.Sprintf("## Reference catalog\n\n%d titles · %d Windows · %d Android · %d shared\n\n%s\n",
		len(rows), report.Windows, report.Android, report.Both, report.Scope)
	if err := os.WriteFile(os.Getenv("GITHUB_STEP_SUMMARY"), []byte(summary), 0600); err != nil {
		t.Fatal(err)
	}
}
