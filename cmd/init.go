package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "カレントフォルダにprompで使用するファイルやフォルダを追加する",
		RunE:  runInit,
	}
}

func runInit(_ *cobra.Command, _ []string) error {
	fmt.Println("prompの初期化を開始します。")

	// カレントフォルダにファイルが存在するか確認
	entries, err := os.ReadDir(".")
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		color.Yellow("警告: カレントフォルダには既にファイルまたはフォルダが存在します。")
		fmt.Printf("以下のファイル/フォルダを作成・追記します: %s, %s\n", templateDir+"/", gitignoreFile)
		if !confirm("処理を続行しますか？") {
			fmt.Println("処理を中断しました。")
			return nil
		}
	}

	// .promp-template ディレクトリとテンプレートファイルを作成
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(templateDir+"/default.txt", []byte(defaultTemplateContent), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(templateDir+"/spec.txt", []byte(specTemplateContent), 0644); err != nil {
		return err
	}
	color.Green("✅ フォルダ '%s' とテンプレートファイルを作成しました。", templateDir)

	// .gitignore を作成または追記
	existingContent, readErr := os.ReadFile(gitignoreFile)
	if readErr == nil {
		// ファイルが存在する場合、重複がなければ追記
		if !strings.Contains(string(existingContent), strings.TrimSpace(gitignoreContent)) {
			f, err := os.OpenFile(gitignoreFile, os.O_APPEND|os.O_WRONLY, 0644)
			if err != nil {
				return err
			}
			defer f.Close()
			if _, err := f.WriteString(gitignoreContent); err != nil {
				return err
			}
			color.Green("✅ '%s' に設定を追記しました。", gitignoreFile)
		} else {
			fmt.Printf("ℹ️ '%s' には既に設定が存在します。\n", gitignoreFile)
		}
	} else {
		// ファイルが存在しない場合は新規作成
		if err := os.WriteFile(gitignoreFile, []byte(strings.TrimSpace(gitignoreContent)), 0644); err != nil {
			return err
		}
		color.Green("✅ '%s' を作成しました。", gitignoreFile)
	}

	color.Green("初期化が完了しました。")
	return nil
}
