package types

import "strings"

type PodType struct {
	Name      string
	Namespace string
	Status    string
}

func (p PodType) StatusClass() string {
	return strings.ToLower(p.Status)
}
