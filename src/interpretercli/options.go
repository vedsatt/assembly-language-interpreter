package interpretercli

import (
	"flag"
	"fmt"
	"io"

	"asmvm/src/vm"
)

type options struct {
	inputPath  string
	outputPath string
	start      int
	end        int
}

const defaultEnd = 7

const usage = `Usage: interpreter -input program.bin -output memory.json [-start 0 -end 7]

  -input   бинарная программа
  -output  файл дампа памяти в json
  -start   первый адрес дампа, по умолчанию 0
  -end     последний адрес включительно, по умолчанию 7
`

// читает пути и диапазон памяти из аргументов
func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("interpreter", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.inputPath, "input", "", "")
	flags.StringVar(&opts.outputPath, "output", "", "")
	flags.IntVar(&opts.start, "start", 0, "")
	flags.IntVar(&opts.end, "end", defaultEnd, "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, fmt.Errorf("лишние аргументы: %v", flags.Args())
	}
	if opts.inputPath == "" || opts.outputPath == "" {
		return options{}, fmt.Errorf("нужны параметры -input и -output")
	}
	if err := vm.CheckRange(opts.start, opts.end); err != nil {
		return options{}, err
	}
	return opts, nil
}
