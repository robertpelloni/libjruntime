package main

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

// syntaxErrorCollector records ANTLR syntax diagnostics instead of printing
// them, so CLI and dashboard paths can fail loudly rather than emitting
// empty or partial output.
type syntaxErrorCollector struct {
	antlr.DefaultErrorListener
	messages []string
}

func newSyntaxErrorCollector() *syntaxErrorCollector {
	return &syntaxErrorCollector{}
}

// SyntaxError implements antlr.ErrorListener.
func (c *syntaxErrorCollector) SyntaxError(_ antlr.Recognizer, _ interface{}, line, column int, msg string, _ antlr.RecognitionException) {
	c.messages = append(c.messages, fmt.Sprintf("line %d:%d %s", line, column, msg))
}

// Err joins collected diagnostics, or returns nil when parsing was clean.
func (c *syntaxErrorCollector) Err() error {
	if len(c.messages) == 0 {
		return nil
	}
	return fmt.Errorf("java syntax error(s): %s", strings.Join(c.messages, "; "))
}

// errorListenerTarget is implemented by generated ANTLR lexers and parsers
// via the embedded BaseRecognizer.
type errorListenerTarget interface {
	RemoveErrorListeners()
	AddErrorListener(antlr.ErrorListener)
}

// attachCollector replaces default console listeners with the collector.
func attachCollector(collector *syntaxErrorCollector, targets ...errorListenerTarget) {
	for _, t := range targets {
		t.RemoveErrorListeners()
		t.AddErrorListener(collector)
	}
}
