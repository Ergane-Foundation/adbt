package components

import (
	"regexp"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

// SearchState tracks an in-progress text query. Screens such as Logcat drive
// it through Start/HandleKey/Clear and read Query, UseRegex, Error and the
// helper accessors to render the active filter.
type SearchState struct {
	Active   bool
	Query    string
	UseRegex bool

	compiled *regexp.Regexp
	Error    string
}

func (s *SearchState) Start() {
	s.Active = true
	s.Query = ""
	s.UseRegex = false
	s.compiled = nil
	s.Error = ""
}

func (s *SearchState) Clear() {
	s.Active = false
	s.Query = ""
	s.UseRegex = false
	s.compiled = nil
	s.Error = ""
}

// ToggleRegex flips the search mode between plain text and regex, then
// recompiles the current query so the new mode takes effect immediately.
func (s *SearchState) ToggleRegex() {
	s.UseRegex = !s.UseRegex
	s.compile()
}

// MatchesLine reports whether line matches the current query.
//
// In regex mode the most recently successful compilation is used even when
// the current query is an invalid pattern, so the visible result set does
// not change while the user fixes a typo. If no regex has compiled yet
// (e.g. the first keystroke produced an invalid pattern) MatchesLine
// returns true so the view is not cleared; an Error is still surfaced via
// Error/ModeLabel for the status line.
func (s *SearchState) MatchesLine(line string) bool {
	if s.Query == "" {
		return true
	}
	if s.UseRegex {
		if s.compiled == nil {
			return true
		}
		return s.compiled.MatchString(line)
	}
	return strings.Contains(strings.ToLower(line), strings.ToLower(s.Query))
}

// CompiledRegex returns the regex currently driving regex-mode highlighting.
// It returns the most recently successful compilation (which may differ from
// Query when Query is an invalid pattern), or nil when not in regex mode or
// no valid pattern has been typed yet.
func (s *SearchState) CompiledRegex() *regexp.Regexp {
	if s.UseRegex {
		return s.compiled
	}
	return nil
}

// ModeLabel returns a short label describing the active search mode.
func (s *SearchState) ModeLabel() string {
	if s.UseRegex {
		return "regex"
	}
	return "text"
}

func (s *SearchState) HandleKey(msg tea.KeyMsg) bool {
	if !s.Active {
		return false
	}

	switch msg.String() {
	case "esc":
		s.Clear()
	case "enter":
		s.Active = false
	case "backspace":
		if len(s.Query) > 0 {
			s.Query = s.Query[:len(s.Query)-1]
			s.compile()
		}
	default:
		if len(msg.Runes) == 1 && unicode.IsPrint(msg.Runes[0]) {
			s.Query += string(msg.Runes)
			s.compile()
		}
	}

	return true
}

// compile tries to compile Query as a regex when in regex mode. On failure
// the previously-compiled regex is left in place so the visible filter and
// highlighting keep working off the last valid pattern, and Error describes
// what went wrong for the status line. On success Error is cleared.
// compile is a no-op in plain-text mode or when the query is empty.
func (s *SearchState) compile() {
	if !s.UseRegex || s.Query == "" {
		s.Error = ""
		s.compiled = nil
		return
	}
	if re, err := regexp.Compile(s.Query); err == nil {
		s.compiled = re
		s.Error = ""
	} else {
		s.Error = err.Error()
	}
}
