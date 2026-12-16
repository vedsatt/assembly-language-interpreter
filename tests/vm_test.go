package tests

import (
	"bytes"
	"strings"
	"testing"

	"asmvm/src/assembler"
	"asmvm/src/vm"
)

// проверяет загрузку, чтение и запись с сохранением знака
func TestMachineMemory(t *testing.T) {
	machine := executeSource(t, "r31 = -17\nmem[5] = r31\nr2 = mem[5]\nmem[6] = r2")
	assertMemory(t, machine, 5, []int64{-17, -17})
}

// проверяет нулевые значения незаписанных регистров и памяти
func TestMachineInitialState(t *testing.T) {
	machine := executeSource(t, "mem[0] = r7\nr8 = mem[500]\nmem[1] = r8")
	assertMemory(t, machine, 0, []int64{0, 0})
}

// проверяет раздельность памяти команд и данных
func TestSeparateMemory(t *testing.T) {
	data := buildProgram(t, "r0 = 77\nmem[0] = r0\nr1 = mem[0]\nmem[1] = r1")
	before := bytes.Clone(data)
	machine, err := vm.Execute(data)
	if err != nil {
		t.Fatal(err)
	}
	assertMemory(t, machine, 0, []int64{77, 77})
	if !bytes.Equal(data, before) {
		t.Fatal("изменился машинный код")
	}
}

// проверяет независимость двух запусков
func TestMachineFreshState(t *testing.T) {
	first := executeSource(t, "r0 = 9\nmem[0] = r0")
	second := executeSource(t, "r1 = mem[0]\nmem[1] = r1")
	assertMemory(t, first, 0, []int64{9})
	assertMemory(t, second, 0, []int64{0, 0})
}

// проверяет работу с последним допустимым адресом
func TestMachineMaxAddress(t *testing.T) {
	machine := executeSource(t, "r0 = 1\nmem[134217727] = r0")
	assertMemory(t, machine, assembler.MaxAddress, []int64{1})
	for _, address := range []int{-1, assembler.MaxAddress + 1} {
		if _, err := machine.Read(address); err == nil {
			t.Fatalf("принят неверный адрес %d", address)
		}
	}
}

// проверяет копирование массива без изменения исходных ячеек
func TestCopyProgram(t *testing.T) {
	machine := executeSource(t, exampleSource(t, "copy"))
	want := []int64{-3, 7, -12, 0, 5, -1, 8, -9}
	assertMemory(t, machine, 100, want)
	assertMemory(t, machine, 200, want)
}

// проверяет модуль отрицательного, положительного и граничного значения
func TestAbsProgram(t *testing.T) {
	machine := executeSource(t, exampleSource(t, "abs"))
	assertMemory(t, machine, 10, []int64{12, 7, 0, 1048576})
}

// проверяет, что abs сохраняет результат в памяти, не меняя регистр
func TestAbsKeepsRegister(t *testing.T) {
	machine := executeSource(t, "r1 = -9\nmem[0] = abs(r1)\nmem[1] = r1")
	assertMemory(t, machine, 0, []int64{9, -9})
}

// проверяет поврежденные программы и позицию неверной команды
func TestMachineInvalidProgram(t *testing.T) {
	for _, data := range [][]byte{nil, {0}, {0, 0, 0, 0, 0, 0}, {1, 0, 0, 0, 0}} {
		if machine, err := vm.Execute(data); err == nil || machine != nil {
			t.Fatalf("принята неверная программа: % X", data)
		}
	}
	data := append(bytes.Clone(specificationBytes[:assembler.InstructionSize]), 7, 0, 0, 0, 0)
	if _, err := vm.Execute(data); err == nil || !strings.Contains(err.Error(), "байт 5:") {
		t.Fatalf("неверная позиция ошибки: %v", err)
	}
}
