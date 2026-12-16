package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"asmvm/src/assembler"
)

// разбирает программу, сохраняет машинный код и выводит результат
func assembleFile(opts options, output io.Writer) error {
	program, err := readProgram(opts.inputPath)
	if err != nil {
		return err
	}
	data, err := assembler.Encode(program)
	if err != nil {
		return err
	}
	if err := writeBinary(opts.inputPath, opts.outputPath, data); err != nil {
		return err
	}
	return printResult(data, opts.testMode, output)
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

// сохраняет байты и не дает перезаписать исходную программу
func writeBinary(inputPath, outputPath string, data []byte) error {
	source, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("не удалось проверить исходный файл: %w", err)
	}
	target, err := os.Stat(outputPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("не удалось проверить выходной файл: %w", err)
	}
	if err == nil && os.SameFile(source, target) {
		return fmt.Errorf("исходный и выходной файлы должны различаться")
	}
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("не удалось записать бинарный файл: %w", err)
	}
	return nil
}
