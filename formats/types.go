package formats

import "vcf-tool/model"

type Reader interface {
	Read() (model.Person, error)
	Close() error
}

type Writer interface {
	Write(p model.Person)
	Close() error
}
