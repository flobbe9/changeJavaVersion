package stringUtils

import "fmt"

// Throws if index is < 0
func CharAt(str string, i int) string {
	return fmt.Sprintf("%c", str[i])
}

func StartsWith(str, search string) bool {
	return CharAt(str, 0) == search
}

func EndsWith(str, search string) bool {
	return CharAt(str, len(str)-1) == search
}