package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"asmvm/src/assembler"
)

const (
	Success    = 0
	Failure    = 1
	UsageError = 2
)

// обрабатывает запуск и возвращает код завершения
func Run(args []string, output, errorOutput io.Writer) int {
	opts, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		if _, err := io.WriteString(output, usage); err != nil {
			return reportError(errorOutput, err, Failure)
		}
		return Success
	}
	if err != nil {
		return reportError(errorOutput, err, UsageError)
	}
	program, err := readProgram(opts.inputPath)
	if err != nil {
		return reportError(errorOutput, err, Failure)
	}
	if err := printProgram(program, opts.testMode, output); err != nil {
		return reportError(errorOutput, err, Failure)
	}
	return Success
}

// открывает исходный файл и передает его парсеру
func readProgram(path string) ([]assembler.Instruction, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть исходный файл: %w", err)
	}
	defer file.Close()
	program, err := assembler.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return program, nil
}

// выводит поля команд в тестовом режиме или их количество
func printProgram(program []assembler.Instruction, testMode bool, output io.Writer) error {
	if !testMode {
		_, err := fmt.Fprintf(output, "Разобрано команд: %d\n", len(program))
		return err
	}
	for _, command := range program {
		_, err := fmt.Fprintf(output, "A=%d, B=%d, C=%d\n", command.A, command.B, command.C)
		if err != nil {
			return err
		}
	}
	return nil
}

// пишет ошибку в stderr и возвращает нужный код
func reportError(output io.Writer, err error, code int) int {
	fmt.Fprintf(output, "Ошибка: %s\n", err)
	return code
}
