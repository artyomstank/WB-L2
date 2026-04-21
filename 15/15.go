package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

type Shell struct {
	reader *bufio.Reader
}

func NewShell() *Shell {
	return &Shell{
		reader: bufio.NewReader(os.Stdin),
	}
}

func main() {
	shell := NewShell()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	go func() {
		for range sigChan {
			fmt.Println("\n^C")
		}
	}()

	shell.Run()
}

func (s *Shell) Run() {
	for {
		fmt.Print("$ ")

		line, err := s.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nexit")
				return
			}
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			continue
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		s.executeLine(line)
	}
}

func (s *Shell) executeLine(line string) {
	line = os.ExpandEnv(line)

	if strings.Contains(line, "&&") {
		parts := strings.Split(line, "&&")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if !s.executeCommand(part) {
				return
			}
		}
		return
	}

	if strings.Contains(line, "||") {
		parts := strings.Split(line, "||")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if s.executeCommand(part) {
				return
			}
		}
		return
	}

	s.executeCommand(line)
}

func (s *Shell) executeCommand(line string) bool {
	if strings.Contains(line, "|") {
		return s.executePipeline(line)
	}

	cmd, inputFile, outputFile, err := s.parseCommand(line)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	if s.executeBuiltin(cmd, inputFile, outputFile) {
		return true
	}

	return s.executeExternal(cmd, inputFile, outputFile)
}

func (s *Shell) parseCommand(line string) ([]string, string, string, error) {
	var inputFile, outputFile string
	parts := strings.Fields(line)

	if len(parts) == 0 {
		return nil, "", "", fmt.Errorf("empty command")
	}

	cmd := []string{}
	for i := 0; i < len(parts); i++ {
		if parts[i] == ">" && i+1 < len(parts) {
			outputFile = parts[i+1]
			i++
		} else if parts[i] == "<" && i+1 < len(parts) {
			inputFile = parts[i+1]
			i++
		} else {
			cmd = append(cmd, parts[i])
		}
	}

	return cmd, inputFile, outputFile, nil
}

func (s *Shell) executeBuiltin(args []string, inputFile, outputFile string) bool {
	_ = inputFile // inputFile not used for built-in commands
	if len(args) == 0 {
		return false
	}

	var output string
	isBuiltin := true

	switch args[0] {
	case "cd":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "cd: missing argument\n")
		} else {
			if err := os.Chdir(args[1]); err != nil {
				fmt.Fprintf(os.Stderr, "cd: %v\n", err)
			}
		}

	case "pwd":
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pwd: %v\n", err)
		} else {
			output = dir + "\n"
		}

	case "echo":
		output = strings.Join(args[1:], " ") + "\n"

	case "kill":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "kill: missing PID\n")
		} else {
			pid, err := strconv.Atoi(args[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "kill: invalid PID: %v\n", err)
			} else {
				proc, err := os.FindProcess(pid)
				if err != nil {
					fmt.Fprintf(os.Stderr, "kill: %v\n", err)
				} else {
					if err := proc.Signal(syscall.SIGTERM); err != nil {
						fmt.Fprintf(os.Stderr, "kill: %v\n", err)
					}
				}
			}
		}

	case "ps":
		isBuiltin = false

	case "exit":
		os.Exit(0)

	default:
		isBuiltin = false
	}

	if isBuiltin && output != "" {
		s.writeOutput(output, outputFile)
	}

	return isBuiltin
}

func (s *Shell) writeOutput(output, outputFile string) {
	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(output), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to file: %v\n", err)
		}
	} else {
		fmt.Print(output)
	}
}

func (s *Shell) executeExternal(args []string, inputFile, outputFile string) bool {
	if len(args) == 0 {
		return false
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if inputFile != "" {
		file, err := os.Open(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
			return false
		}
		defer file.Close()
		cmd.Stdin = file
	}

	if outputFile != "" {
		file, err := os.Create(outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			return false
		}
		defer file.Close()
		cmd.Stdout = file
	}

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	return true
}

func (s *Shell) executePipeline(line string) bool {
	commands := strings.Split(line, "|")
	if len(commands) < 2 {
		return s.executeCommand(line)
	}

	var cmds []*exec.Cmd

	for i, cmdStr := range commands {
		cmdStr = strings.TrimSpace(cmdStr)
		args, _, _, err := s.parseCommand(cmdStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing command: %v\n", err)
			return false
		}

		if len(args) == 0 {
			continue
		}

		cmd := exec.Command(args[0], args[1:]...)

		if i > 0 {
			cmd.Stdin, _ = cmds[i-1].StdoutPipe()
		} else {
			cmd.Stdin = os.Stdin
		}

		if i == len(commands)-1 {
			cmd.Stdout = os.Stdout
		}

		cmd.Stderr = os.Stderr
		cmds = append(cmds, cmd)
	}

	for i, cmd := range cmds {
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting command %d: %v\n", i, err)
			return false
		}
	}

	success := true
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			if i == len(cmds)-1 {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				success = false
			}
		}
	}

	return success
}
