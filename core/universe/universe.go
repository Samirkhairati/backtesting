// Package universe holds the preset symbol lists an experiment can select by name.
package universe

import "slices"

// Symbols returns a copy of the tickers in the named universe, or false if there is no such universe.
func Symbols(name string) ([]string, bool) {
	switch name {
	case "sp500":
		return slices.Clone(sp500), true
	case "nasdaq100":
		return slices.Clone(nasdaq100), true
	}
	return nil, false
}
