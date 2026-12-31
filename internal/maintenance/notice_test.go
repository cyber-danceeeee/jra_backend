package maintenance

import (
	"strings"
	"testing"
)

func TestSanitizeMaintenanceNotice(t *testing.T) {
	got := SanitizeNotice(`<span style="color:#ff0000;position:absolute" onclick="x()">告知</span><font color="#ff0000">紅色</font><br><a href="javascript:alert(1)">不可</a><a href="https://jra.jp/" onmouseover="x()">官方</a><script>alert(1)</script>`)
	for _, want := range []string{`<span style="color:#ff0000">告知</span>`, `<span style="color:#ff0000">紅色</span>`, `<br>`, `不可`, `<a href="https://jra.jp/" target="_blank" rel="noopener noreferrer">官方</a>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, forbidden := range []string{"javascript:", "onclick", "onmouseover", "<script", "alert(1)", "position:absolute"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("unexpected %q in %q", forbidden, got)
		}
	}
}
