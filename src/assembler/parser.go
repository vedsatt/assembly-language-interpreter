package assembler

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var (
	loadPattern  = regexp.MustCompile(`^r([0-9]+)\s*=\s*([+-]?[0-9]+)$`)
	readPattern  = regexp.MustCompile(`^r([0-9]+)\s*=\s*mem\[\s*([0-9]+)\s*\]$`)
	writePattern = regexp.MustCompile(`^mem\[\s*([0-9]+)\s*\]\s*=\s*r([0-9]+)$`)
	absPattern   = regexp.MustCompile(`^mem\[\s*([0-9]+)\s*\]\s*=\s*abs\(\s*r([0-9]+)\s*\)$`)
)

// читает строки программы и собирает список команд
func Parse(input io.Reader) ([]Instruction, error) {
	scanner := bufio.NewScanner(input)
	var program []Instruction
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line, _, _ := strings.Cut(scanner.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		command, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("строка %d: %w", lineNumber, err)
		}
		program = append(program, command)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения программы: %w", err)
	}
	if len(program) == 0 {
		return nil, fmt.Errorf("программа не содержит команд")
	}
	return program, nil
}

// определяет команду по записи и разбирает ее операнды
func parseLine(line string) (Instruction, error) {
	if parts := loadPattern.FindStringSubmatch(line); parts != nil {
		return parseLoad(parts[1], parts[2])
	}
	if parts := readPattern.FindStringSubmatch(line); parts != nil {
		return parseRead(parts[1], parts[2])
	}
	if parts := writePattern.FindStringSubmatch(line); parts != nil {
		return parseStore(WriteMemory, parts[1], parts[2])
	}
	if parts := absPattern.FindStringSubmatch(line); parts != nil {
		return parseStore(Absolute, parts[1], parts[2])
	}
	return Instruction{}, fmt.Errorf("неизвестная команда или неверный синтаксис: %s", line)
}
