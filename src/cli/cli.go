package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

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
	if err := assembleFile(opts, output); err != nil {
		return reportError(errorOutput, err, Failure)
	}
	return Success
}

// выводит байты команд в тестовом режиме и размер файла
func printResult(data []byte, testMode bool, output io.Writer) error {
	if testMode {
		for offset := 0; offset < len(data); offset += assembler.InstructionSize {
			var parts []string
			for _, value := range data[offset : offset+assembler.InstructionSize] {
				parts = append(parts, fmt.Sprintf("0x%02X", value))
			}
			if _, err := fmt.Fprintln(output, strings.Join(parts, ", ")); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(output, "Размер файла: %d байт\n", len(data))
	return err
}

// пишет ошибку в stderr и возвращает нужный код
func reportError(output io.Writer, err error, code int) int {
	fmt.Fprintf(output, "Ошибка: %s\n", err)
	return code
}
