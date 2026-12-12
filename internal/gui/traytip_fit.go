package gui

import (
	"strings"
	"unicode/utf16"
)

// NOTIFYICONDATA.szTip has 128 WCHARs including its terminating NUL (#9938).
const trayTipWindowsMax = 127

func trayTipUnits(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// Keep the account names and percentages ahead of reset times and pace.
// Only Windows needs this limit. The menu bar's window picks still apply
// to the figures, while the tooltip starts with every window.
func trayTipWindows(tip string) string {
	excess := trayTipUnits(tip) - trayTipWindowsMax
	if excess <= 0 {
		return tip
	}
	lines := strings.Split(tip, "\n")
	for i := len(lines) - 1; i > 0 && excess > 0; i-- {
		if lines[i-1] == "" || strings.HasPrefix(lines[i-1], "⚠ ") {
			continue // account name
		}
		pct := strings.IndexByte(lines[i], '%')
		if pct < 0 {
			continue
		}
		if tail := strings.Index(lines[i][pct:], " · "); tail >= 0 {
			end := pct + tail
			excess -= trayTipUnits(lines[i][end:])
			lines[i] = lines[i][:end]
		}
	}
	if excess <= 0 {
		return strings.Join(lines, "\n")
	}

	// Shorten overlong names before giving up complete quota lines.
	for i, line := range lines {
		if strings.HasPrefix(line, "⚠ ") || (i > 0 && lines[i-1] != "" && !strings.HasPrefix(lines[i-1], "⚠ ")) {
			continue
		}
		width := trayTipUnits(line)
		if width > 24 {
			lines[i] = trayTipCut(line, max(24, width-excess))
			excess -= width - trayTipUnits(lines[i])
			if excess <= 0 {
				return strings.Join(lines, "\n")
			}
		}
	}

	// Prefer a complete line and an omission mark to a partial number.
	for i := len(lines) - 1; i > 0; i-- {
		excess -= 1 + trayTipUnits(lines[i])
		if excess <= -2 {
			return strings.TrimSpace(strings.Join(lines[:i], "\n")) + "\n…"
		}
	}
	return trayTipCut(lines[0], trayTipWindowsMax)
}

func trayTipCut(s string, limit int) string {
	if trayTipUnits(s) <= limit {
		return s
	}
	for i, r := range s {
		limit -= utf16.RuneLen(r)
		if limit < 1 {
			return strings.TrimSpace(s[:i]) + "…"
		}
	}
	return s
}
