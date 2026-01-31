package main

import (
	"os"
	"strings"
	"unicode"
)

// Redirect описывает перенаправление ввода/вывода.
type Redirect struct {
	Type string // ">" или "<"
	File string
}

// Command — одна команда с аргументами и редиректами.
type Command struct {
	Name   string
	Args   []string
	Stdin  string // путь для <
	Stdout string // путь для >
}

// Pipeline — цепочка команд, соединённых |.
type Pipeline struct {
	Commands []Command
}

// Job — последовательность пайплайнов с операторами && и ||.
type Job struct {
	Pipelines []Pipeline
	Ops       []string // "&&" или "||" между пайплайнами
}

// expandEnv подставляет переменные окружения $VAR и ${VAR}.
func expandEnv(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '$' && i+1 < len(s) {
			i++
			var name string
			if s[i] == '{' {
				i++
				end := strings.IndexByte(s[i:], '}')
				if end >= 0 {
					name = s[i : i+end]
					i += end + 1
				} else {
					b.WriteByte('$')
					b.WriteString(s[i-1:])
					return b.String() + s[i:]
				}
			} else if isNameChar(s[i]) {
				start := i
				for i < len(s) && isNameChar(s[i]) {
					i++
				}
				name = s[start:i]
			} else {
				b.WriteByte('$')
				continue
			}
			if name != "" {
				b.WriteString(os.Getenv(name))
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isNameChar(c byte) bool {
	return c == '_' || unicode.IsLetter(rune(c)) || unicode.IsNumber(rune(c))
}

// parseJob разбирает строку в Job (пайплайны и && / ||).
func parseJob(line string) *Job {
	line = strings.TrimSpace(line)
	if line == "" {
		return &Job{}
	}
	// Разбиваем по && и || с сохранением разделителей.
	var pipelines []Pipeline
	var ops []string
	for {
		pipeline, op, rest := splitConditional(line)
		if pipeline != nil {
			pipelines = append(pipelines, *pipeline)
		}
		if rest == "" {
			break
		}
		ops = append(ops, op)
		line = rest
	}
	return &Job{Pipelines: pipelines, Ops: ops}
}

// splitConditional возвращает первый пайплайн, оператор (&& или ||) и остаток.
func splitConditional(s string) (p *Pipeline, op string, rest string) {
	s = strings.TrimLeft(s, " \t")
	if s == "" {
		return nil, "", ""
	}
	// Ищем первый && или || вне кавычек (упрощённо — без кавычек).
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' || s[i] == '"' {
			quote := s[i]
			i++
			for i < len(s) && s[i] != quote {
				i++
			}
			if i < len(s) {
				i++
			}
			continue
		}
		if i+1 < len(s) && s[i:i+2] == "&&" {
			first := strings.TrimSpace(s[:i])
			rest = strings.TrimSpace(s[i+2:])
			pl := parsePipeline(first)
			return &pl, "&&", rest
		}
		if i+1 < len(s) && s[i:i+2] == "||" {
			first := strings.TrimSpace(s[:i])
			rest = strings.TrimSpace(s[i+2:])
			pl := parsePipeline(first)
			return &pl, "||", rest
		}
	}
	pl := parsePipeline(s)
	return &pl, "", ""
}

// parsePipeline разбирает строку в пайплайн (команды, разделённые |).
func parsePipeline(s string) Pipeline {
	var commands []Command
	for {
		cmd, rest := splitPipeline(s)
		if cmd.Name != "" || len(cmd.Args) > 0 || cmd.Stdin != "" || cmd.Stdout != "" {
			commands = append(commands, cmd)
		}
		if rest == "" {
			break
		}
		s = rest
	}
	return Pipeline{Commands: commands}
}

// splitPipeline возвращает первую команду до | и остаток.
func splitPipeline(s string) (cmd Command, rest string) {
	s = strings.TrimLeft(s, " \t")
	if s == "" {
		return cmd, ""
	}
	// Парсим по словам с учётом >, < и |
	var words []string
	var current strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '|' && (i == 0 || s[i-1] != '\\') {
			if current.Len() > 0 {
				words = append(words, expandEnv(strings.TrimSpace(current.String())))
				current.Reset()
			}
			rest = strings.TrimSpace(s[i+1:])
			break
		}
		if (s[i] == ' ' || s[i] == '\t') && current.Len() > 0 {
			words = append(words, expandEnv(strings.TrimSpace(current.String())))
			current.Reset()
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			continue
		}
		if s[i] == '>' && (i == 0 || s[i-1] != '\\') {
			if current.Len() > 0 {
				words = append(words, expandEnv(strings.TrimSpace(current.String())))
				current.Reset()
			}
			i++
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			fileStart := i
			for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '|' && s[i] != '<' && s[i] != '>' {
				i++
			}
			cmd.Stdout = expandEnv(strings.TrimSpace(s[fileStart:i]))
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			continue
		}
		if s[i] == '<' && (i == 0 || s[i-1] != '\\') {
			if current.Len() > 0 {
				words = append(words, expandEnv(strings.TrimSpace(current.String())))
				current.Reset()
			}
			i++
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			fileStart := i
			for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '|' && s[i] != '<' && s[i] != '>' {
				i++
			}
			cmd.Stdin = expandEnv(strings.TrimSpace(s[fileStart:i]))
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			continue
		}
		if s[i] != ' ' && s[i] != '\t' {
			current.WriteByte(s[i])
		}
		i++
	}
	if current.Len() > 0 {
		words = append(words, expandEnv(strings.TrimSpace(current.String())))
	}
	if len(words) > 0 {
		cmd.Name = words[0]
		cmd.Args = words[1:]
	}
	return cmd, rest
}
