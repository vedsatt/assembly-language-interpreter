package interpretercli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"asmvm/src/assembler"
	"asmvm/src/vm"
)

const (
	Success    = 0
	Failure    = 1
	UsageError = 2
)

// обрабатывает запуск интерпретатора и ошибки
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
	if err := runFile(opts, output); err != nil {
		return reportError(errorOutput, err, Failure)
	}
	return Success
}

// читает машинный код, выполняет его и сохраняет дамп
func runFile(opts options, output io.Writer) error {
	data, err := os.ReadFile(opts.inputPath)
	if err != nil {
		return fmt.Errorf("не удалось прочитать программу: %w", err)
	}
	machine, err := vm.Execute(data)
	if err != nil {
		return fmt.Errorf("%s: %w", opts.inputPath, err)
	}
	if err := saveDump(opts, machine); err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Выполнено команд: %d\n", len(data)/assembler.InstructionSize)
	return err
}

// пишет ошибку в stderr и возвращает код завершения
func reportError(output io.Writer, err error, code int) int {
	fmt.Fprintf(output, "Ошибка: %s\n", err)
	return code
}
