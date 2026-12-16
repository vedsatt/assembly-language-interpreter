package interpretercli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"asmvm/src/vm"
)

// сохраняет готовый дамп через временный файл
func saveDump(opts options, machine *vm.Machine) error {
	if err := checkOutputPath(opts.inputPath, opts.outputPath); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(opts.outputPath), ".dump-*")
	if err != nil {
		return fmt.Errorf("не удалось создать файл дампа: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := machine.WriteDump(file, opts.start, opts.end); err != nil {
		return fmt.Errorf("не удалось записать дамп: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("не удалось закрыть файл дампа: %w", err)
	}
	if err := os.Rename(file.Name(), opts.outputPath); err != nil {
		return fmt.Errorf("не удалось сохранить дамп: %w", err)
	}
	return nil
}

// не дает сохранить дамп поверх бинарной программы
func checkOutputPath(inputPath, outputPath string) error {
	source, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("не удалось проверить программу: %w", err)
	}
	target, err := os.Stat(outputPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("не удалось проверить путь дампа: %w", err)
	}
	if err == nil && os.SameFile(source, target) {
		return fmt.Errorf("программа и дамп должны быть разными файлами")
	}
	return nil
}
