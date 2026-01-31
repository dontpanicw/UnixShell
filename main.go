package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	// Ctrl+C (SIGINT) не завершает шелл, только текущую команду
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	go func() {
		for range sigChan {
			// Игнорируем в основном процессе шелла
		}
	}()

	if len(os.Args) > 1 {
		// Режим скрипта: выполнить файл
		runScript(os.Args[1])
		return
	}

	runREPL()
}

func runREPL() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ")
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				fmt.Println()
				os.Exit(0)
			}
			fmt.Fprintf(os.Stderr, "read: %v\n", err)
			continue
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		job := parseJob(line)
		runJob(job)
	}
}

func runScript(path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open %s: %v\n", path, err)
		os.Exit(1)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		job := parseJob(line)
		runJob(job)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read script: %v\n", err)
		os.Exit(1)
	}
}
