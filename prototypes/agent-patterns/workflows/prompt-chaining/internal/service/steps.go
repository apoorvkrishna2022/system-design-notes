package service

import (
	"fmt"
	"strings"
)

// ReleaseNotes is a three-step chain: outline, then announcement, then a short
// version for a text message.
func ReleaseNotes() []Step {
	return []Step{
		{
			Name:   "outline",
			System: "Write an outline of release notes, one bullet per line starting with '- '. Include a bullet about breaking changes.",
			Prompt: func(input, _ string) string { return "Changes:\n" + input },
			Gate:   OutlineGate,
		},
		{
			Name:   "draft",
			System: "Turn the outline into a short announcement. Keep every point.",
			Prompt: func(_, outline string) string { return "Outline:\n" + outline },
			Gate:   MaxLen(400),
		},
		{
			Name:   "sms",
			System: "Compress the announcement to a text message of at most 120 characters.",
			Prompt: func(_, draft string) string { return draft },
			Gate:   MaxLen(120),
		},
	}
}

// OutlineGate requires at least two bullets, one of them about breaking changes.
func OutlineGate(out string) error {
	bullets, breaking := 0, false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			bullets++
			breaking = breaking || strings.Contains(strings.ToLower(line), "breaking")
		}
	}
	switch {
	case bullets < 2:
		return fmt.Errorf("need at least 2 bullets, got %d", bullets)
	case !breaking:
		return fmt.Errorf("no bullet mentions breaking changes")
	}
	return nil
}

// MaxLen rejects empty output and output longer than n characters.
func MaxLen(n int) func(string) error {
	return func(out string) error {
		switch l := len([]rune(strings.TrimSpace(out))); {
		case l == 0:
			return fmt.Errorf("empty answer")
		case l > n:
			return fmt.Errorf("%d characters, limit %d", l, n)
		}
		return nil
	}
}
