package formats

import (
	"bufio"
	"io"
	"os"
	"strings"
	"vcf-tool/model"
	"vcf-tool/util"
)

type TxtReader struct {
	file    *os.File
	scanner *bufio.Scanner
}

func NewTxtReader(file string) (Reader, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	return TxtReader{file: f, scanner: bufio.NewScanner(f)}, nil
}

func (txt TxtReader) Read() (model.Person, error) {
	if !txt.scanner.Scan() {
		return model.Person{}, io.EOF
	}

	line := txt.scanner.Text()
	if line == "" {
		return model.Person{}, model.ErrEmptyLine
	}

	fn, ln := util.RandName(line)
	ph := util.MakeMap(strings.Trim(line, ","), "CELL")

	return model.Person{FirstName: fn, LastName: ln, Phones: ph}, nil
}

func (r TxtReader) Close() error {
	return r.file.Close()
}
