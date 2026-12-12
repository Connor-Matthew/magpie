package gui

import (
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func trayTipTestUnits(s string) int { return len(utf16.Encode([]rune(s))) }

// #9938: two Claude accounts and two ChatGPT accounts overflowed
// NOTIFYICONDATA.szTip's 127 UTF-16 units, and Windows cut the last line
// where it stood ("6 天 20"). Drop the last reset time to keep all four figures.
func TestWindowsTrayTipFitsTheShell(t *testing.T) {
	tip := "Claude Code · A\n5 小时 剩余 43.0% · 4 分钟 后重置\n7 天 剩余 78% · 5 天 4 小时 后重置\n\n" +
		"ChatGPT · 主\n5 小时 剩余 86% · 1 小时 55 分 后重置\n7 天 剩余 98% · 6 天 20 小时 后重置"
	if n := trayTipTestUnits(tip); n <= 127 {
		t.Fatalf("the reported tip is %d units, want over 127", n)
	}
	want := "Claude Code · A\n5 小时 剩余 43.0% · 4 分钟 后重置\n7 天 剩余 78% · 5 天 4 小时 后重置\n\n" +
		"ChatGPT · 主\n5 小时 剩余 86% · 1 小时 55 分 后重置\n7 天 剩余 98%"
	got := trayTipWindows(tip)
	if got != want {
		t.Fatalf("tooltip %q, want %q", got, want)
	}
	if n := trayTipTestUnits(got); n > 127 {
		t.Errorf("tooltip is %d units, want 127 at most", n)
	}
	for _, line := range strings.Split(got, "\n") {
		if line != "" && !strings.Contains(tip, line) {
			t.Errorf("line %q was cut where it stood", line)
		}
	}
}

// A name or alias longer than the room left is cut at a rune boundary, so
// an emoji is never split into a lone surrogate, and the first window
// line's figure stays whole under it.
func TestWindowsTrayTipCutsALongAliasWhole(t *testing.T) {
	body := "5 小时 剩余 43.0%"
	tip := strings.Repeat("🧩", 70) + "\n" + body
	got := trayTipWindows(tip)
	if n := trayTipTestUnits(got); n > 127 {
		t.Fatalf("tooltip is %d units: %q", n, got)
	}
	if !utf8.ValidString(got) || strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("tooltip is not whole UTF-8: %q", got)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 2 || lines[1] != body {
		t.Fatalf("tooltip %q, want the window line whole", got)
	}
	if !strings.HasPrefix(lines[0], "🧩") || !strings.HasSuffix(lines[0], "…") {
		t.Errorf("account line %q, want the alias cut with an ellipsis", lines[0])
	}
}

// The warning a tooltip opens with (trayEgressTip) says why the accounts
// cannot be read, so it is the last thing given up.
func TestWindowsTrayTipKeepsAWarning(t *testing.T) {
	warning := "⚠ Claude's way out to the internet is in a region Anthropic doesn't list"
	tip := warning + "\nClaude Code · A\n5 小时 剩余 43.0% · 4 分钟 后重置\n7 天 剩余 78% · 5 天 4 小时 后重置"
	got := trayTipWindows(tip)
	if n := trayTipTestUnits(got); n > 127 {
		t.Fatalf("tooltip is %d units: %q", n, got)
	}
	if !strings.HasPrefix(got, warning+"\n") {
		t.Errorf("tooltip %q, want the warning whole first", got)
	}
	if !strings.Contains(got, "5 小时 剩余 43.0%") {
		t.Errorf("tooltip %q, want the first window line under the warning", got)
	}
}

func TestWindowsTrayTipOmitsWholeRows(t *testing.T) {
	row := "Window with no reset time 50% left"
	tip := "Account" + strings.Repeat("\n"+row, 5)
	if got, want := trayTipWindows(tip), "Account"+strings.Repeat("\n"+row, 3)+"\n…"; got != want {
		t.Errorf("tooltip %q, want %q", got, want)
	}
}

// The limit itself: 127 units stay as they are, one more is fitted.
func TestWindowsTrayTipKeepsTheLimit(t *testing.T) {
	for _, tip := range []string{"", "magpie\nToday: no requests yet", strings.Repeat("a", 127)} {
		if got := trayTipWindows(tip); got != tip {
			t.Errorf("tooltip %q, want it as it is", got)
		}
	}
	got := trayTipWindows(strings.Repeat("a", 128))
	if want := strings.Repeat("a", 126) + "…"; got != want {
		t.Errorf("tooltip %q, want %q", got, want)
	}
	if n := trayTipTestUnits(got); n > 127 {
		t.Errorf("tooltip is %d units, want 127 at most", n)
	}
}
