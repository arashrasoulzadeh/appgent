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

func TestQARejectsEmptySource(t *testing.T) {
	agent := &QAAgent{}
	out, err := agent.Execute(context.Background(), temporal.QAInput{})
	if err != nil {
		t.Fatal(err)
	}
	if out.Passed || len(out.Issues) != 1 || out.Issues[0].Severity != "blocking" {
		t.Fatalf("expected blocking empty-source issue, got %+v", out)
	}
}
