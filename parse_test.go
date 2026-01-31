package main

import (
	"os"
	"reflect"
	"testing"
)

func TestExpandEnv(t *testing.T) {
	os.Setenv("TESTVAR", "value1")
	defer os.Unsetenv("TESTVAR")
	if got := expandEnv("$TESTVAR"); got != "value1" {
		t.Errorf("expandEnv($TESTVAR) = %q, want value1", got)
	}
	if got := expandEnv("${TESTVAR}"); got != "value1" {
		t.Errorf("expandEnv(${TESTVAR}) = %q, want value1", got)
	}
	if got := expandEnv("a$TESTVAR b"); got != "avalue1 b" {
		t.Errorf("expandEnv(a$TESTVAR b) = %q", got)
	}
}

func TestParseJob(t *testing.T) {
	job := parseJob("echo hello")
	if len(job.Pipelines) != 1 || len(job.Ops) != 0 {
		t.Fatalf("expected one pipeline, got %d pipelines, %d ops", len(job.Pipelines), len(job.Ops))
	}
	pl := job.Pipelines[0]
	if len(pl.Commands) != 1 {
		t.Fatalf("expected one command, got %d", len(pl.Commands))
	}
	if pl.Commands[0].Name != "echo" || !reflect.DeepEqual(pl.Commands[0].Args, []string{"hello"}) {
		t.Errorf("command = %v", pl.Commands[0])
	}
}

func TestParsePipeline(t *testing.T) {
	job := parseJob("echo foo | cat")
	if len(job.Pipelines) != 1 {
		t.Fatalf("expected one pipeline")
	}
	pl := job.Pipelines[0]
	if len(pl.Commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(pl.Commands))
	}
	if pl.Commands[0].Name != "echo" || !reflect.DeepEqual(pl.Commands[0].Args, []string{"foo"}) {
		t.Errorf("first command = %v", pl.Commands[0])
	}
	if pl.Commands[1].Name != "cat" || len(pl.Commands[1].Args) != 0 {
		t.Errorf("second command = %v", pl.Commands[1])
	}
}

func TestParseConditional(t *testing.T) {
	job := parseJob("pwd && echo ok")
	if len(job.Pipelines) != 2 || len(job.Ops) != 1 {
		t.Fatalf("expected 2 pipelines, 1 op, got %d pipelines, %d ops", len(job.Pipelines), len(job.Ops))
	}
	if job.Ops[0] != "&&" {
		t.Errorf("op = %q", job.Ops[0])
	}
}

func TestParseRedirect(t *testing.T) {
	job := parseJob("echo x > out.txt")
	if len(job.Pipelines) != 1 || len(job.Pipelines[0].Commands) != 1 {
		t.Fatalf("expected one command")
	}
	cmd := job.Pipelines[0].Commands[0]
	if cmd.Stdout != "out.txt" {
		t.Errorf("Stdout = %q", cmd.Stdout)
	}
	job2 := parseJob("cat < in.txt")
	if len(job2.Pipelines) != 1 || len(job2.Pipelines[0].Commands) != 1 {
		t.Fatalf("expected one command")
	}
	cmd2 := job2.Pipelines[0].Commands[0]
	if cmd2.Stdin != "in.txt" {
		t.Errorf("Stdin = %q", cmd2.Stdin)
	}
}
