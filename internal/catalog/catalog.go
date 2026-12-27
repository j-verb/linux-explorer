// Package catalog embeds the offline Linux dictionary.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/j-verb/linux-explorer/internal/reference"
)

//go:embed linux.json
var linuxJSON []byte

func Linux() ([]reference.Entry, error) {
	var entries []reference.Entry
	if err := json.Unmarshal(linuxJSON, &entries); err != nil {
		return nil, fmt.Errorf("decode Linux dictionary: %w", err)
	}
	return entries, nil
}
