package steam

import (
	"strings"
	"testing"
)

func TestHikariIntroStripsWrapTag(t *testing.T) {
	body := `
<section>
<h3>游戏介绍</h3>
<div class="wrap"><p>由Navel制作的恋爱冒险游戏。</p><p>对应1920x1080。</p></div>
<div class="intro-pic"></div>
</section>`
	got := hikariIntro(body)
	for _, n := range []string{`class="wrap"`, "<div", "<p>"} {
		if strings.Contains(got, n) {
			t.Fatalf("intro still has HTML crumbs: %q", got)
		}
	}
	if !strings.Contains(got, "Navel") || !strings.Contains(got, "1920x1080") {
		t.Fatalf("intro missing body text: %q", got)
	}
}
