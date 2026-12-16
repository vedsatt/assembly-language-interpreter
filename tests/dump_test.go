package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	"asmvm/src/assembler"
)

// проверяет формат json, включение обеих границ и нулевые ячейки
func TestMemoryDump(t *testing.T) {
	machine := executeSource(t, "r0 = -7\nmem[10] = r0\nr0 = 9\nmem[12] = r0")
	var output bytes.Buffer
	if err := machine.WriteDump(&output, 10, 12); err != nil {
		t.Fatal(err)
	}
	var got memoryDump
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := memoryDump{Start: 10, End: 12, Values: []int64{-7, 0, 9}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %v, ожидалось %v", got, want)
	}
}

// проверяет дамп одной ячейки на верхней границе памяти
func TestSingleCellDump(t *testing.T) {
	machine := executeSource(t, "r0 = 5\nmem[134217727] = r0")
	var output bytes.Buffer
	if err := machine.WriteDump(&output, assembler.MaxAddress, assembler.MaxAddress); err != nil {
		t.Fatal(err)
	}
	var got memoryDump
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Values, []int64{5}) {
		t.Fatalf("неверный дамп: %v", got)
	}
}

// проверяет неверные границы без частичного вывода
func TestInvalidDumpRange(t *testing.T) {
	machine := executeSource(t, "r0 = 1")
	for _, bounds := range [][2]int{{-1, 0}, {2, 1}, {0, assembler.MaxAddress + 1}} {
		var output bytes.Buffer
		if err := machine.WriteDump(&output, bounds[0], bounds[1]); err == nil || output.Len() != 0 {
			t.Fatalf("принят неверный диапазон: %v", bounds)
		}
	}
}

// проверяет передачу ошибки от потока вывода
func TestDumpWriteError(t *testing.T) {
	machine := executeSource(t, "r0 = 1")
	for _, end := range []int{7, 5000} {
		if err := machine.WriteDump(brokenWriter{}, 0, end); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("ожидалась ошибка записи, получено %v", err)
		}
	}
}
