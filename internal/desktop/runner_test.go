package desktop

import (
	"testing"

	"github.com/rafialfauzan/layrd/pkg/config"
)

func TestBrowserURL(t *testing.T) {
	tests := []struct {
		name string
		cfg  *config.Config
		want string
	}{
		{
			name: "nil config defaults to health endpoint",
			cfg:  nil,
			want: "http://localhost:8080/health",
		},
		{
			name: "pure API mode opens health endpoint",
			cfg:  &config.Config{AppPort: "9090", SPAEnabled: false},
			want: "http://localhost:9090/health",
		},
		{
			name: "SPA mode opens application root",
			cfg:  &config.Config{AppPort: "8080", SPAEnabled: true},
			want: "http://localhost:8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BrowserURL(tt.cfg); got != tt.want {
				t.Errorf("BrowserURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWindowTitle(t *testing.T) {
	if got := WindowTitle(nil, "Layrd"); got != "Layrd" {
		t.Errorf("WindowTitle(nil) = %q, want %q", got, "Layrd")
	}
	if got := WindowTitle(&config.Config{AppName: "Probus", AppPort: "8080"}, "Layrd"); got != "Probus (:8080)" {
		t.Errorf("WindowTitle() = %q, want %q", got, "Probus (:8080)")
	}
}

func TestStripANSIAndNormalizeCRLF(t *testing.T) {
	raw := "\x1b[97;42m 200 \x1b[0m GET /api/v1/users\nline2\r\nline3\rline4"
	got := normalizeCRLF(stripANSI(raw))
	want := " 200  GET /api/v1/users\r\nline2\r\nline3\r\nline4"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
