package tests

import (
	"errors"
	"io"
	"strings"
	"testing"

	"asmvm/src/assembler"
)

// проверяет отклонение неверных команд и операндов
func TestInvalidCommands(t *testing.T) {
	for _, test := range invalidCases {
		t.Run(test.name, func(t *testing.T) {
			program, err := assembler.Parse(strings.NewReader(test.source))
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("ожидалась ошибка %q, получено %v", test.message, err)
			}
			if program != nil {
				t.Fatalf("при ошибке вернулась часть программы: %v", program)
			}
		})
	}
}

// проверяет номер строки с учетом комментариев и пустых строк
func TestErrorLine(t *testing.T) {
	source := "# комментарий\n\nr1 = 5\nr32 = 1\n"
	_, err := assembler.Parse(strings.NewReader(source))
	if err == nil || !strings.Contains(err.Error(), "строка 4:") {
		t.Fatalf("ожидалась ошибка в строке 4, получено %v", err)
	}
}

type brokenReader struct{}

// имитирует ошибку чтения
func (brokenReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

// проверяет передачу ошибки от источника данных
func TestReadError(t *testing.T) {
	_, err := assembler.Parse(brokenReader{})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("ожидалась ошибка чтения, получено %v", err)
	}
}
