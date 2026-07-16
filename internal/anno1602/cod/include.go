package cod

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func (c *Cod) handleInclude(line string, linenumber int) (bool, error) {
	line = strings.ReplaceAll(line, " ", "")
	matches := regexSearch(`^(Include):\s*\"([\a-zA-Z\-_.]+)\"$`, line)
	if len(matches) > 0 {
		if c.resolver == nil {
			return false, fmt.Errorf("Include requires a file resolver")
		}
		file := matches[1]
		path, err := c.resolver.FindPathForFile(file)
		if err != nil {
			return false, err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return false, err
		}

		lines, err := readLines(b)
		if err != nil {
			return false, err
		}
		c.Lines = slices.Insert(c.Lines, linenumber, lines...)
		return true, nil
	}
	return false, nil
}
