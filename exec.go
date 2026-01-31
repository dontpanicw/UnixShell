package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// runBuiltin выполняет встроенную команду. Возвращает (true, exitCode) если команда встроенная.
func runBuiltin(cmd Command) (bool, int) {
	if cmd.Name == "" {
		return true, 0
	}
	switch cmd.Name {
	case "cd":
		return true, builtinCd(cmd.Args)
	case "pwd":
		return true, builtinPwd(cmd.Args)
	case "echo":
		return true, builtinEcho(cmd.Args)
	case "kill":
		return true, builtinKill(cmd.Args)
	case "ps":
		return true, builtinPs(cmd.Args)
	default:
		return false, 0
	}
}

func builtinCd(args []string) int {
	path := ""
	if len(args) > 0 {
		path = args[0]
	} else {
		path = os.Getenv("HOME")
		if path == "" {
			fmt.Fprintln(os.Stderr, "cd: HOME not set")
			return 1
		}
	}
	if err := os.Chdir(path); err != nil {
		fmt.Fprintf(os.Stderr, "cd: %v\n", err)
		return 1
	}
	return 0
}

func builtinPwd(args []string) int {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "pwd: %v\n", err)
		return 1
	}
	fmt.Println(dir)
	return 0
}

func builtinEcho(args []string) int {
	for i, a := range args {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(a)
	}
	fmt.Println()
	return 0
}

func builtinKill(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "kill: usage: kill <pid>")
		return 1
	}
	sig := syscall.SIGTERM
	pidArg := 0
	if len(args) >= 2 && (args[0] == "-9" || args[0] == "-SIGKILL") {
		sig = syscall.SIGKILL
		pidArg = 1
	}
	pid, err := strconv.Atoi(args[pidArg])
	if err != nil {
		fmt.Fprintf(os.Stderr, "kill: %v\n", err)
		return 1
	}
	if err := syscall.Kill(pid, sig); err != nil {
		fmt.Fprintf(os.Stderr, "kill: %v\n", err)
		return 1
	}
	return 0
}

func builtinPs(args []string) int {
	// Используем внешнюю команду ps, если доступна, иначе простой вывод
	c := exec.Command("ps", "-e")
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ps: %v\n", err)
		return 1
	}
	return 0
}

// runCommand выполняет одну команду (встроенную или внешнюю). stdin/stdout — для пайплайна.
func runCommand(cmd Command, stdin *os.File, stdout *os.File) int {
	if ok, code := runBuiltin(cmd); ok {
		return code
	}
	// Внешняя команда
	c := exec.Command(cmd.Name, cmd.Args...)
	if stdin != nil {
		c.Stdin = stdin
	} else if cmd.Stdin != "" {
		f, err := os.Open(cmd.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", cmd.Name, err)
			return 1
		}
		defer f.Close()
		c.Stdin = f
	} else {
		c.Stdin = os.Stdin
	}
	if stdout != nil {
		c.Stdout = stdout
	} else if cmd.Stdout != "" {
		f, err := os.Create(cmd.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", cmd.Name, err)
			return 1
		}
		defer f.Close()
		c.Stdout = f
	} else {
		c.Stdout = os.Stdout
	}
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "%s: %v\n", cmd.Name, err)
		return 1
	}
	return 0
}

// runPipeline выполняет пайплайн: cmd1 | cmd2 | ...
func runPipeline(p Pipeline) int {
	if len(p.Commands) == 0 {
		return 0
	}
	if len(p.Commands) == 1 {
		return runCommand(p.Commands[0], nil, nil)
	}
	// Создаём пайпы между командами
	type pipeEnds struct{ r, w *os.File }
	pipes := make([]pipeEnds, len(p.Commands)-1)
	for i := range pipes {
		r, w, err := os.Pipe()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pipe: %v\n", err)
			return 1
		}
		pipes[i] = pipeEnds{r, w}
	}
	// Закрыть все пайпы по завершении
	defer func() {
		for _, p := range pipes {
			p.r.Close()
			p.w.Close()
		}
	}()

	var started []*exec.Cmd
	lastCode := 0

	for i, command := range p.Commands {
		var stdin *os.File
		var stdout *os.File

		if i == 0 {
			if command.Stdin != "" {
				f, err := os.Open(command.Stdin)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%s: %v\n", command.Name, err)
					return 1
				}
				defer f.Close()
				stdin = f
			} else {
				stdin = os.Stdin
			}
		} else {
			stdin = pipes[i-1].r
		}

		if i == len(p.Commands)-1 {
			if command.Stdout != "" {
				f, err := os.Create(command.Stdout)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%s: %v\n", command.Name, err)
					return 1
				}
				defer f.Close()
				stdout = f
			} else {
				stdout = os.Stdout
			}
		} else {
			stdout = pipes[i].w
		}

		if ok, _ := runBuiltin(command); ok {
			lastCode = runCommand(command, stdin, stdout)
			if stdout != os.Stdout && stdout != nil {
				stdout.Close()
			}
		} else {
			c := exec.Command(command.Name, command.Args...)
			c.Stdin = stdin
			c.Stdout = stdout
			c.Stderr = os.Stderr
			if err := c.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", command.Name, err)
				return 1
			}
			started = append(started, c)
		}
	}

	// Закрываем записывающие концы пайпов в родителе, чтобы дочерние процессы получили EOF
	for _, p := range pipes {
		p.w.Close()
	}

	for i, c := range started {
		err := c.Wait()
		if i == len(started)-1 {
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					lastCode = exitErr.ExitCode()
				} else {
					lastCode = 1
				}
			}
		}
		_ = err
	}
	return lastCode
}

// runJob выполняет Job: пайплайны с && и ||.
func runJob(job *Job) int {
	if job == nil || len(job.Pipelines) == 0 {
		return 0
	}
	code := runPipeline(job.Pipelines[0])
	for i, op := range job.Ops {
		if op == "&&" && code != 0 {
			return code
		}
		if op == "||" && code == 0 {
			return code
		}
		code = runPipeline(job.Pipelines[i+1])
	}
	return code
}
