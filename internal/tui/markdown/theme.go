package markdown

import "charm.land/glamour/v2/ansi"

// CustomDarkStyleConfig is the markdown style for dark terminals.
var CustomDarkStyleConfig = ansi.StyleConfig{
	Document: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockPrefix: "",
			BlockSuffix: "",
			Prefix:      "",
		},
		Margin:      uintPtr(0),
		IndentToken: stringPtr(""),
		Indent:      uintPtr(0),
	},
	Paragraph: ansi.StyleBlock{
		Margin:      uintPtr(0),
		IndentToken: stringPtr(""),
		Indent:      uintPtr(0),
		StylePrimitive: ansi.StylePrimitive{
			BlockPrefix: "",
			BlockSuffix: "",
			Prefix:      "",
		},
	},
	BlockQuote: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{},
		Indent:         uintPtr(1),
		IndentToken:    stringPtr("│ "),
	},
	List: ansi.StyleList{
		LevelIndent: 2,
	},
	// Headings are told apart by style instead of by "#" markers, and each
	// one is followed by a blank line.
	Heading: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
			Color:       stringPtr("#666CA6"),
			Bold:        boolPtr(true),
		},
	},
	H1: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix:          " ",
			Suffix:          " ",
			Color:           stringPtr("255"),
			BackgroundColor: stringPtr("#666CA6"),
			Bold:            boolPtr(true),
		},
	},
	H2: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:     stringPtr("255"),
			Underline: boolPtr(true),
		},
	},
	H3: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color: stringPtr("253"),
		},
	},
	H4: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color: stringPtr("250"),
		},
	},
	H5: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color: stringPtr("248"),
		},
	},
	H6: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:  stringPtr("246"),
			Bold:   boolPtr(false),
			Italic: boolPtr(true),
		},
	},
	Strikethrough: ansi.StylePrimitive{
		CrossedOut: boolPtr(true),
	},
	Emph: ansi.StylePrimitive{
		Italic: boolPtr(true),
	},
	Strong: ansi.StylePrimitive{
		Bold: boolPtr(true),
	},
	HorizontalRule: ansi.StylePrimitive{
		Color:  stringPtr("240"),
		Format: "\n--------\n",
	},
	Item: ansi.StylePrimitive{
		BlockPrefix: "• ",
	},
	Enumeration: ansi.StylePrimitive{
		BlockPrefix: ". ",
	},
	Task: ansi.StyleTask{
		StylePrimitive: ansi.StylePrimitive{},
		Ticked:         "[✓] ",
		Unticked:       "[ ] ",
	},
	Link: ansi.StylePrimitive{
		Color:       stringPtr("#666CA6"),
		Underline:   boolPtr(false),
		BlockPrefix: "",
		BlockSuffix: "",
		Format:      "",
	},
	LinkText: ansi.StylePrimitive{
		Color: stringPtr("#666CA6"),
		Bold:  boolPtr(true),
	},
	Image: ansi.StylePrimitive{
		Underline: boolPtr(false),
		Color:     stringPtr("#666CA6"),
		Bold:      boolPtr(false),
		Format:    "",
	},
	ImageText: ansi.StylePrimitive{
		Color:  stringPtr("#666CA6"),
		Bold:   boolPtr(true),
		Format: "",
	},
	// Inline code is shown on a background instead of between backticks.
	// InitializeMarkdownStyle replaces the background with one a little
	// lighter than the terminal's. The padding uses non-breaking spaces so a
	// line never breaks inside it.
	Code: ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Color:           stringPtr("#E2E1ED"),
			BackgroundColor: stringPtr(defaultDarkCodeBackground),
			Prefix:          "\u00a0",
			Suffix:          "\u00a0",
		},
	},
	CodeBlock: ansi.StyleCodeBlock{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: stringPtr("244"),
			},
			Margin: uintPtr(0),
		},
		Chroma: &ansi.Chroma{
			Text: ansi.StylePrimitive{
				Color: stringPtr("#C4C4C4"),
			},
			Error: ansi.StylePrimitive{
				Color:           stringPtr("#F1F1F1"),
				BackgroundColor: stringPtr("#F05B5B"),
			},
			Comment: ansi.StylePrimitive{
				Color: stringPtr("#676767"),
			},
			CommentPreproc: ansi.StylePrimitive{
				Color: stringPtr("#FF875F"),
			},
			Keyword: ansi.StylePrimitive{
				Color: stringPtr("#00AAFF"),
			},
			KeywordReserved: ansi.StylePrimitive{
				Color: stringPtr("#FF5FD2"),
			},
			KeywordNamespace: ansi.StylePrimitive{
				Color: stringPtr("#FF5F87"),
			},
			KeywordType: ansi.StylePrimitive{
				Color: stringPtr("#6E6ED8"),
			},
			Operator: ansi.StylePrimitive{
				Color: stringPtr("#EF8080"),
			},
			Punctuation: ansi.StylePrimitive{
				Color: stringPtr("#E8E8A8"),
			},
			Name: ansi.StylePrimitive{
				Color: stringPtr("#C4C4C4"),
			},
			NameBuiltin: ansi.StylePrimitive{
				Color: stringPtr("#FF8EC7"),
			},
			NameTag: ansi.StylePrimitive{
				Color: stringPtr("#B083EA"),
			},
			NameAttribute: ansi.StylePrimitive{
				Color: stringPtr("#7A7AE6"),
			},
			NameClass: ansi.StylePrimitive{
				Color:     stringPtr("#F1F1F1"),
				Underline: boolPtr(true),
				Bold:      boolPtr(true),
			},
			NameDecorator: ansi.StylePrimitive{
				Color: stringPtr("#FFFF87"),
			},
			NameFunction: ansi.StylePrimitive{
				Color: stringPtr("#00D787"),
			},
			LiteralNumber: ansi.StylePrimitive{
				Color: stringPtr("#6EEFC0"),
			},
			LiteralString: ansi.StylePrimitive{
				Color: stringPtr("#C69669"),
			},
			LiteralStringEscape: ansi.StylePrimitive{
				Color: stringPtr("#AFFFD7"),
			},
			GenericDeleted: ansi.StylePrimitive{
				Color: stringPtr("#FD5B5B"),
			},
			GenericEmph: ansi.StylePrimitive{
				Italic: boolPtr(true),
			},
			GenericInserted: ansi.StylePrimitive{
				Color: stringPtr("#00D787"),
			},
			GenericStrong: ansi.StylePrimitive{
				Bold: boolPtr(true),
			},
			GenericSubheading: ansi.StylePrimitive{
				Color: stringPtr("#777777"),
			},
			Background: ansi.StylePrimitive{
				BackgroundColor: stringPtr("#373737"),
			},
		},
	},
	Table: ansi.StyleTable{
		StyleBlock: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Format:  " ",
				Conceal: boolPtr(true),
			},
		},
		CenterSeparator: stringPtr(""),
		ColumnSeparator: stringPtr(""),
		RowSeparator:    stringPtr(""),
	},
	DefinitionDescription: ansi.StylePrimitive{
		BlockPrefix: " ",
	},
}

func boolPtr(b bool) *bool { return &b }

func stringPtr(s string) *string { return &s }

func uintPtr(u uint) *uint { return &u }
