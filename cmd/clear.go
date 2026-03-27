package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func newClearCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clear",
		Short: "'.promp-in' と '.promp-out' ディレクトリを削除する",
		RunE:  runClear,
	}
}

func runClear(_ *cobra.Command, _ []string) error {
	fmt.Println("一時ディレクトリのクリーンアップを開始します。")

	dirsToDelete := []string{inputDir, outputDir}
	var existingDirs []string
	for _, d := range dirsToDelete {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			existingDirs = append(existingDirs, d)
		}
	}

	if len(existingDirs) == 0 {
		fmt.Printf("ℹ️ 削除対象のディレクトリ (%s) は見つかりませんでした。\n", strings.Join(dirsToDelete, ", "))
		return nil
	}

	fmt.Printf("以下のディレクトリとその内容を全て削除します: %s\n", color.RedString(strings.Join(existingDirs, ", ")))
	if !confirm("よろしいですか？") {
		fmt.Println("処理を中断しました。")
		return nil
	}

	fmt.Println("")
	for _, dir := range existingDirs {
		if err := os.RemoveAll(dir); err != nil {
			color.Red("❌ エラー: '%s' の削除中にエラーが発生しました: %v", dir, err)
			continue
		}
		color.Green("✅ ディレクトリ '%s' を削除しました。", dir)
	}

	color.Green("\nクリーンアップが完了しました。")
	return nil
}
