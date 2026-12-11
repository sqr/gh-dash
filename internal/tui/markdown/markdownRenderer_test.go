package markdown

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

func TestGetMarkdownRendererNilContext(t *testing.T) {
	markdownStyle = nil
	markdownStyleSource = ""

	require.NotPanics(t, func() {
		renderer := GetMarkdownRenderer(80, nil)
		rendered, err := renderer.Render("# hello")
		require.NoError(t, err)
		require.NotEmpty(t, rendered)
	})
}

func TestInitializeMarkdownStyleNilContext(t *testing.T) {
	markdownStyle = nil
	markdownStyleSource = ""

	require.NotPanics(t, func() {
		InitializeMarkdownStyle(nil)
	})

	require.NotNil(t, markdownStyle)
}

var sgrPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

const sampleMarkdown = "# Title\nIntro with `inline code` here.\n\n## Summary\nText under summary.\n### Details\nMore text.\n###### Smallest\nLast line."

func renderWith(t *testing.T, ctx *context.ProgramContext) (raw string, lines []string) {
	t.Helper()
	markdownStyle = nil
	markdownStyleSource = ""
	InitializeMarkdownStyle(ctx)
	r := GetMarkdownRenderer(60, ctx)
	out, err := r.Render(sampleMarkdown)
	require.NoError(t, err)
	for _, l := range strings.Split(sgrPattern.ReplaceAllString(out, ""), "\n") {
		lines = append(lines, strings.TrimRight(l, "  "))
	}
	return out, lines
}

func lineIndex(lines []string, text string) int {
	for i, l := range lines {
		if strings.TrimSpace(l) == text {
			return i
		}
	}
	return -1
}

func TestHeadingsRenderWithoutMarkersAndWithSpaceBelow(t *testing.T) {
	for name, dark := range map[string]bool{"dark": true, "light": false} {
		t.Run(name, func(t *testing.T) {
			_, lines := renderWith(t, &context.ProgramContext{HasDarkBackground: dark})

			for _, heading := range []string{"Title", "Summary", "Details", "Smallest"} {
				i := lineIndex(lines, heading)
				require.NotEqual(t, -1, i, "heading %q not rendered on its own line:\n%s",
					heading, strings.Join(lines, "\n"))
				require.Less(t, i+1, len(lines))
				require.Empty(t, strings.TrimSpace(lines[i+1]), "no blank line under %q", heading)
			}
			require.NotContains(t, strings.Join(lines, "\n"), "#")
		})
	}
}

func TestInlineCodeUsesBackgroundInsteadOfBackticks(t *testing.T) {
	bg := color.RGBA{R: 0x1E, G: 0x1E, B: 0x2E, A: 0xFF}
	raw, lines := renderWith(t, &context.ProgramContext{
		HasDarkBackground:  true,
		TerminalBackground: bg,
	})

	text := strings.Join(lines, "\n")
	require.Contains(t, text, "inline code")
	require.NotContains(t, text, "`")

	want := inlineCodeBackground(bg, true)
	var r, g, b int
	_, err := fmt.Sscanf(want, "#%02X%02X%02X", &r, &g, &b)
	require.NoError(t, err)
	require.Contains(t, raw, fmt.Sprintf("48;2;%d;%d;%d", r, g, b))
}

func TestInlineCodeBackground(t *testing.T) {
	require.Equal(t, defaultDarkCodeBackground, inlineCodeBackground(nil, true))
	require.Equal(t, defaultLightCodeBackground, inlineCodeBackground(nil, false))

	// A little lighter than a dark background.
	require.Equal(t, "#1F1F1F", inlineCodeBackground(color.Black, true))
	require.Equal(
		t,
		"#393947",
		inlineCodeBackground(color.RGBA{R: 0x1E, G: 0x1E, B: 0x2E, A: 0xFF}, true),
	)

	// A little darker than a light background.
	require.Equal(t, "#F0F0F0", inlineCodeBackground(color.White, false))
}
