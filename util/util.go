package util

import (
	"hash/fnv"
	"math/rand"
	"path/filepath"
	"strings"
)

var stubNames = []string{
	"Rose",
	"Fire",
	"Lake",
	"River",
	"Moon",
	"Train",
	"Sun",
	"Needle",
	"Fries",
	"Step",
	"Never",
}

func RandName(phone string) (string, string) {
	h := fnv.New64()
	h.Write([]byte(phone))
	s := h.Sum64()

	r := rand.New(rand.NewSource(int64(s) ^ rand.Int63()))

	i1 := r.Intn(len(stubNames))
	i2 := r.Intn(len(stubNames))

	return stubNames[i1], stubNames[i2]
}

func MakeMap(v, t string) map[string]string {
	ret := make(map[string]string, 0)
	arr := strings.SplitSeq(v, ";")

	for el := range arr {
		ret[el] = t
	}

	return ret
}

func GetOrNone[T any](slice []T, index int) (T, bool) {
	if index < len(slice) {
		return slice[index], true
	}
	var zero T
	return zero, false
}

func FileNameWithoutExtension(name string) string {
	name = filepath.Base(name)

	if name == "." || name == "" {
		return "phones"
	}

	ext := filepath.Ext(name)
	if ext == "" {
		return name
	}

	return name[:len(name)-len(ext)]
}
