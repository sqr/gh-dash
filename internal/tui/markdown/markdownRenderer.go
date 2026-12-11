package markdown

import (
	"fmt"
	"image/color"
	"math"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	log "charm.land/log/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

var (
	markdownStyle       *ansi.StyleConfig
	markdownStyleSource string
)

// Inline code backgrounds used when the terminal doesn't report its own
// background color.
const (
	defaultDarkCodeBackground  = "#303030"
	defaultLightCodeBackground = "#EEEEEE"
)

// How far the inline code background moves from the terminal's background:
// toward white on dark terminals, toward black on light ones.
const (
	darkCodeBackgroundLift   = 0.12
	lightCodeBackgroundShade = 0.06
)

// inlineCodeBackground returns a background for inline code that stands out a
// little from the terminal's background bg: a bit lighter on a dark terminal,
// a bit darker on a light one.
func inlineCodeBackground(bg color.Color, dark bool) string {
	if bg == nil {
		if dark {
			return defaultDarkCodeBackground
		}
		return defaultLightCodeBackground
	}

	r, g, b, _ := bg.RGBA()
	shift := func(c uint32) uint8 {
		v := float64(c >> 8)
		if dark {
			v += (255 - v) * darkCodeBackgroundLift
		} else {
			v -= v * lightCodeBackgroundShade
		}
		return uint8(math.Round(v))
	}
	return fmt.Sprintf("#%02X%02X%02X", shift(r), shift(g), shift(b))
}

// customLightStyleConfig is glamour's light style with the same changes as
// CustomDarkStyleConfig: no "#" markers before headings, and inline code on a
// background instead of between backticks.
func customLightStyleConfig() ansi.StyleConfig {
	style := styles.LightStyleConfig
	for _, h := range []*ansi.StyleBlock{
		&style.H2, &style.H3, &style.H4, &style.H5, &style.H6,
	} {
		h.Prefix = ""
	}
	style.H2.Underline = boolPtr(true)
	style.H6.Italic = boolPtr(true)
	style.Code.Prefix = "\u00a0"
	style.Code.Suffix = "\u00a0"
	style.Code.BlockPrefix = ""
	style.Code.BlockSuffix = ""
	return style
}

func InitializeMarkdownStyle(ctx *context.ProgramContext) {
	if markdownStyle != nil && markdownStyleSource == "bubbletea" {
		log.Debugf("InitializeMarkdownStyle: keeping existing bubbletea style")
		return
	}

	hasDarkBackground := true
	backgroundSource := "default"
	var terminalBackground color.Color
	if ctx != nil {
		hasDarkBackground = ctx.HasDarkBackground
		backgroundSource = ctx.BackgroundSource
		terminalBackground = ctx.TerminalBackground
	}

	var style ansi.StyleConfig
	if hasDarkBackground {
		style = CustomDarkStyleConfig
	} else {
		style = customLightStyleConfig()
	}
	style.Code.BackgroundColor = stringPtr(
		inlineCodeBackground(terminalBackground, hasDarkBackground),
	)
	markdownStyle = &style
	markdownStyleSource = backgroundSource

	log.Debugf(
		"InitializeMarkdownStyle: assigned ctx.hasDarkBackground=%t, markdownStyleSource=%q",
		hasDarkBackground,
		markdownStyleSource,
	)
}

func GetMarkdownRenderer(width int, ctx *context.ProgramContext) glamour.TermRenderer {
	if markdownStyle == nil {
		InitializeMarkdownStyle(ctx)
	}

	markdownRenderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(*markdownStyle),
		glamour.WithWordWrap(width),
	)
	if err != nil || markdownRenderer == nil {
		// Return a fallback renderer that just returns input unchanged
		fallback, _ := glamour.NewTermRenderer()
		if fallback != nil {
			return *fallback
		}
		// If even fallback fails, panic with helpful message
		msg := "unknown error"
		if err != nil {
			msg = err.Error()
		}
		panic("failed to create markdown renderer: " + msg)
	}

	return *markdownRenderer
}
