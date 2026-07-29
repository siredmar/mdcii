package core

import "strings"

type ID string

func (id ID) Child(child string) ID {
	child = strings.Trim(child, "/")
	if id == "" {
		return ID(child)
	}
	if child == "" {
		return id
	}
	return ID(string(id) + "/" + child)
}

func (id ID) Valid() bool {
	return id != "" && !strings.HasPrefix(string(id), "/") && !strings.HasSuffix(string(id), "/") && !strings.Contains(string(id), "//")
}
