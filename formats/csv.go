package formats

import (
	"encoding/csv"
	"os"
	"vcf-tool/model"
	"vcf-tool/util"
)

type CSVReader struct {
	file *os.File
	csv  *csv.Reader
}

func NewCSVReader(file string) (Reader, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	return CSVReader{file: f, csv: csv.NewReader(f)}, nil
}

func (r CSVReader) Read() (model.Person, error) {
	rec, err := r.csv.Read()
	if err != nil {
		return model.Person{}, err
	}

	var person model.Person

	if phone, ok := util.GetOrNone(rec, 0); ok {
		person.Phones = util.MakeMap(phone, "CELL")
	}

	if email, ok := util.GetOrNone(rec, 1); ok {
		person.Emails = util.MakeMap(email, "HOME")
	}

	if firstname, ok := util.GetOrNone(rec, 2); ok {
		person.LastName = firstname
	}

	if lastname, ok := util.GetOrNone(rec, 3); ok {
		person.LastName = lastname
	}

	if note, ok := util.GetOrNone(rec, 4); ok {
		person.Note = note
	}

	if person.FirstName == "" && person.LastName == "" {
		firstname, lastname := util.RandName(person.Phones["CELL"])
		if person.FirstName == "" {
			person.FirstName = firstname
		}
		if person.LastName == "" {
			person.LastName = lastname
		}
	}

	return person, nil
}

func (r CSVReader) Close() error {
	return r.file.Close()
}
