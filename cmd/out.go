package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/fatih/color"
	gitignore "github.com/sabhiram/go-gitignore"
	"github.com/spf13/cobra"
)

func newOutCmd() *cobra.Command {
	var templateName string
	var exclude []string

	cmd := &cobra.Command{
		Use:   "out [file_patterns...]",
		Short: "指定されたファイルを埋め込んだプロンプトを出力する",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runOut(args, templateName, exclude)
		},
	}

	cmd.Flags().StringVarP(&templateName, "template", "t", "default", "プロンプト作成時のテンプレート名を指定します。")
	cmd.Flags().StringArrayVarP(&exclude, "exclude", "e", []string{}, "除外するファイルパターンを指定します。ワイルドカード使用可。")

	return cmd
}

func runOut(filePatterns []string, templateName string, exclude []string) error {
	if len(filePatterns) == 0 {
		color.Yellow("注意: 既存ファイルパスが指定されていないため、プロンプトに既存ファイルの内容は反映されません。")
	}

	// テンプレートファイルのパスを解決
	templateFile := filepath.Join(templateDir, templateName+".txt")
	if _, err := os.Stat(templateFile); os.IsNotExist(err) {
		color.Red("エラー: テンプレート '%s' が見つかりません。", templateFile)
		return nil
	}

	// ワイルドカードを展開してファイルリストを収集
	fileSet := make(map[string]struct{})
	fsys := os.DirFS(".")
	for _, pattern := range filePatterns {
		// パスセパレータを正規化し、先頭の "./" を除去
		pattern = strings.TrimPrefix(filepath.ToSlash(pattern), "./")
		matches, err := doublestar.Glob(fsys, pattern)
		if err != nil {
			color.Yellow("  - パターン展開エラー: %s (%v)", pattern, err)
			continue
		}
		for _, m := range matches {
			fileSet[m] = struct{}{}
		}
	}

	uniqueFiles := make([]string, 0, len(fileSet))
	for f := range fileSet {
		uniqueFiles = append(uniqueFiles, f)
	}
	sort.Strings(uniqueFiles)

	// .gitignoreに基づいてファイルをフィルタリング
	if gi, err := gitignore.CompileIgnoreFile(gitignoreFile); err == nil {
		filtered := make([]string, 0, len(uniqueFiles))
		ignoredCount := 0
		for _, f := range uniqueFiles {
			if gi.MatchesPath(f) {
				ignoredCount++
			} else {
				filtered = append(filtered, f)
			}
		}
		if ignoredCount > 0 {
			fmt.Printf("ℹ️ .gitignore に基づき %d 個のファイルを除外します。\n", ignoredCount)
		}
		uniqueFiles = filtered
	}

	// --excludeオプションに基づいてファイルをフィルタリング
	if len(exclude) > 0 {
		gi := gitignore.CompileIgnoreLines(exclude...)
		filtered := make([]string, 0, len(uniqueFiles))
		excludedCount := 0
		for _, f := range uniqueFiles {
			if gi.MatchesPath(f) {
				excludedCount++
			} else {
				filtered = append(filtered, f)
			}
		}
		if excludedCount > 0 {
			fmt.Printf("ℹ️ --exclude オプションに基づき %d 個のファイルを除外します。\n", excludedCount)
		}
		uniqueFiles = filtered
	}

	// パターン指定済みでファイルが0件の場合はエラー
	if len(uniqueFiles) == 0 && len(filePatterns) > 0 {
		color.Red("エラー: 指定されたパターンに一致するファイルが見つかりませんでした。")
		return nil
	}

	fmt.Printf("ℹ️ %d個のファイルを処理対象とします。内容を読み込みます...\n", len(uniqueFiles))

	// 各ファイルの内容をヘッダー付きで収集
	var contentParts []string
	for _, f := range uniqueFiles {
		info, err := os.Stat(f)
		if err != nil || info.IsDir() {
			continue
		}
		content, err := os.ReadFile(f)
		if err != nil {
			color.Yellow("  - 読み込み失敗: %s (%v)", f, err)
			continue
		}
		posixPath := filepath.ToSlash(f)
		contentParts = append(contentParts, fmt.Sprintf("---- %s ----\n%s", posixPath, string(content)))
		fmt.Printf("  - 読み込み成功: %s\n", posixPath)
	}

	// テンプレートにファイル内容を埋め込む
	templateContent, err := os.ReadFile(templateFile)
	if err != nil {
		return err
	}

	filesAsString := "なし"
	if len(contentParts) > 0 {
		filesAsString = strings.Join(contentParts, "\n\n")
	}

	finalPrompt := strings.ReplaceAll(string(templateContent), "{json_diff_rule}", jsonDiffRule)
	finalPrompt = strings.ReplaceAll(finalPrompt, "{existing_files}", filesAsString)

	// タイムスタンプ付きファイル名でプロンプトを出力
	timestamp := time.Now().Format("20060102-150405")

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}
	outputPath := filepath.Join(outputDir, "out-"+timestamp+".txt")
	if err := os.WriteFile(outputPath, []byte(finalPrompt), 0644); err != nil {
		return err
	}
	color.Green("\nプロンプトを '%s' に出力しました。", outputPath)

	// LLM出力貼り付け用の空ファイルを作成
	if err := os.MkdirAll(inputDir, 0755); err != nil {
		return err
	}
	inputPath := filepath.Join(inputDir, "in-"+timestamp+".txt")
	if err := os.WriteFile(inputPath, []byte(""), 0644); err != nil {
		return err
	}
	color.Green("LLMの出力を貼り付けるための空ファイル '%s' を作成しました。", inputPath)

	return nil
}
