package carousel

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/exp/golden"
)

func TestOverflow(t *testing.T) {
	w := 69
	m := NewModel(
		WithHeight(1),
		WithWidth(w),
		WithOverflowIndicators("←", "→"),
		WithSeparators(),
		WithItems(
			[]string{
				" Mine (0) ",
				" Review (1) ",
				" All (560) ",
				" Scratch (0) ",
				" Scratch (0) ",
			},
		),
	)
	v := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Repeat("-", w),
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			Render(m.View()),
	)
	golden.RequireEqual(t, v)
}

func TestOverflow_LastItemSelected(t *testing.T) {
	w := 69
	m := NewModel(
		WithHeight(1),
		WithWidth(w),
		WithOverflowIndicators("←", "→"),
		WithSeparators(),
		WithItems(
			[]string{
				" Mine (0) ",
				" Review (1) ",
				" All (560) ",
				" Scratch (0) ",
				" Scratch (0) ",
			},
		),
	)
	m.SetCursor(4)
	v := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Repeat("-", w),
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			Render(m.View()),
	)
	golden.RequireEqual(t, v)
}

func TestOverflow_WithRightIndicator(t *testing.T) {
	w := 69
	m := NewModel(
		WithHeight(1),
		WithWidth(w),
		WithOverflowIndicators("←", "→"),
		WithSeparators(),
		WithItems(
			[]string{
				" Mine (0) ",
				" Review (1) ",
				" All (560) ",
				" Scratch (1) ",
				" Scratch (2) ",
				" Scratch (3) ",
			},
		),
	)
	v := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Repeat("-", w),
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			Render(m.View()),
	)
	golden.RequireEqual(t, v)
}

func TestOverflow_WithLeftIndicator(t *testing.T) {
	w := 69
	m := NewModel(
		WithHeight(1),
		WithWidth(w),
		WithOverflowIndicators("←", "→"),
		WithSeparators(),
		WithItems(
			[]string{
				" Mine (0) ",
				" Review (1) ",
				" All (560) ",
				" Scratch (1) ",
				" Scratch (2) ",
				" Scratch (3) ",
			},
		),
	)
	m.SetCursor(4)
	v := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Repeat("-", w),
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			Render(m.View()),
	)
	golden.RequireEqual(t, v)
}

func TestNoItems(t *testing.T) {
	w := 69
	m := NewModel(
		WithHeight(1),
		WithWidth(w),
		WithOverflowIndicators("←", "→"),
		WithSeparators(),
		WithItems(
			[]string{},
		),
	)
	v := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Repeat("-", w),
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			Render(m.View()),
	)
	golden.RequireEqual(t, v)
}

func TestMoveStopsAtTheEndsByDefault(t *testing.T) {
	m := NewModel(WithWidth(80), WithItems([]string{"a", "b", "c"}))
	m.MoveLeft()
	if got := m.SelectedItem(); got != "a" {
		t.Fatalf("left from the first item: got %q, want a", got)
	}
	m.SetCursor(2)
	m.MoveRight()
	if got := m.SelectedItem(); got != "c" {
		t.Fatalf("right from the last item: got %q, want c", got)
	}
}

func TestMoveWrapsAround(t *testing.T) {
	m := NewModel(WithWidth(80), WithItems([]string{"a", "b", "c"}), WithWrapAround(true))
	m.MoveLeft()
	if got := m.SelectedItem(); got != "c" {
		t.Fatalf("left from the first item: got %q, want c", got)
	}
	m.MoveRight()
	if got := m.SelectedItem(); got != "a" {
		t.Fatalf("right from the last item: got %q, want a", got)
	}
	m.MoveRight()
	if got := m.SelectedItem(); got != "b" {
		t.Fatalf("right from the first item: got %q, want b", got)
	}
}

func TestWrapAroundWithNoItems(t *testing.T) {
	m := NewModel(WithWidth(80), WithWrapAround(true))
	m.MoveLeft()
	m.MoveRight()
	if got := m.Cursor(); got != 0 {
		t.Fatalf("cursor with no items: got %d, want 0", got)
	}
}
