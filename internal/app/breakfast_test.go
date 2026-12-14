package app

import "testing"

func TestSheetCSVURL(t *testing.T) {
	const base = "https://docs.google.com/spreadsheets/d/1AbC-dEf_123"

	tests := []struct {
		name string
		link string
		want string
	}{
		{"bare link exports the first tab", base, base + "/export?format=csv"},
		{"trailing slash", base + "/", base + "/export?format=csv"},
		{"edit link without gid", base + "/edit?usp=sharing", base + "/export?format=csv"},
		{"gid in query and fragment", base + "/edit?gid=1187927921#gid=1187927921", base + "/export?format=csv&gid=1187927921"},
		{"gid in fragment only", base + "/edit#gid=513262905", base + "/export?format=csv&gid=513262905"},
		{"gid after another query param", base + "/edit?usp=sharing&gid=0", base + "/export?format=csv&gid=0"},
		{"non-Sheets link is left as is", "http://localhost:8080/menu", "http://localhost:8080/menu/export?format=csv"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sheetCSVURL(tt.link); got != tt.want {
				t.Errorf("sheetCSVURL(%q) = %q, want %q", tt.link, got, tt.want)
			}
		})
	}
}
