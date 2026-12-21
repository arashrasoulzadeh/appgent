package agents

import (
	"context"
	"strings"
	"testing"

	"github.com/arashrasoulzadeh/appgent/internal/temporal"
)

func TestQARequiresBuildRunner(t *testing.T) {
	previous := builder
	builder = nil
	t.Cleanup(func() { builder = previous })
	agent := &QAAgent{}
	out, err := agent.Execute(context.Background(), temporal.QAInput{
		Files: map[string]string{"package.json": "{}"},
	})
	if err == nil || !strings.Contains(err.Error(), "build runner not configured") {
		t.Fatalf("expected missing runner error, got %v", err)
	}
	if out.Passed {
		t.Fatal("QA passed without build evidence")
	}
}
