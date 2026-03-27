package cmd

import (
	"fmt"
	"strings"
)

// confirm はユーザーに確認プロンプトを表示し、y/yes の場合 true を返す
func confirm(prompt string) bool {
	fmt.Printf("%s [y/N]: ", prompt)
	var input string
	fmt.Scanln(&input) //nolint:errcheck
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}
