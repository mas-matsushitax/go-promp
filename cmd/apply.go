package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// change はJSON差分の1エントリを表す
type change struct {
	FilePath  string `json:"file_path"`
	Operation string `json:"operation"`
	Content   string `json:"content"`
}

// diffData はLLMが出力するJSON差分全体を表す
type diffData struct {
	Changes []change `json:"changes"`
}

func newApplyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "apply [apply_file]",
		Short: "LLMが出力したJSON差分ファイルを適用する",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runApply,
	}
}

func runApply(_ *cobra.Command, args []string) error {
	var targetFilePath string

	if len(args) == 0 {
		fmt.Printf("ℹ️ ファイルが指定されていないため、'%s/' 内の最新ファイルを検索します...\n", inputDir)
		latest, err := findLatestInputFile()
		if err != nil {
			color.Red("エラー: %v", err)
			return nil
		}
		color.Green("✅ 最新ファイル '%s' を適用対象とします。", latest)
		targetFilePath = latest
	} else {
		targetFilePath = args[0]
	}

	if _, err := os.Stat(targetFilePath); os.IsNotExist(err) {
		color.Red("エラー: ファイル '%s' が見つかりません。", targetFilePath)
		return nil
	}

	fmt.Printf("📖 ファイル '%s' を読み込んで差分情報を解析します...\n", targetFilePath)

	content, err := os.ReadFile(targetFilePath)
	if err != nil {
		color.Red("エラー: ファイルの読み込み中に予期せぬ問題が発生しました: %v", err)
		return nil
	}

	// ```json ... ``` ブロックからJSONを抽出
	jsonStr := extractJSON(string(content))
	// ノーブレークスペース（U+00A0）を通常スペースに置換
	jsonStr = strings.ReplaceAll(jsonStr, "\u00a0", " ")

	var data diffData
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		color.Red("エラー: ファイルのJSON形式が正しくありません。")
		return nil
	}

	if len(data.Changes) == 0 {
		color.Yellow("警告: 適用する変更がJSON内に見つかりませんでした。")
		return nil
	}

	fmt.Println("\n以下の変更が適用されます：")
	for _, c := range data.Changes {
		switch strings.ToUpper(c.Operation) {
		case "CREATE":
			color.Green("  [CREATE] %s", c.FilePath)
		case "UPDATE":
			color.Yellow("  [UPDATE] %s", c.FilePath)
		case "DELETE":
			color.Red("  [DELETE] %s", c.FilePath)
		default:
			fmt.Printf("  [%s] %s\n", strings.ToUpper(c.Operation), c.FilePath)
		}
	}

	if !confirm("\n処理を続行しますか？") {
		fmt.Println("処理を中断しました。")
		return nil
	}

	fmt.Println("\nパッチの適用を開始します...")
	for _, c := range data.Changes {
		if c.Operation == "" || c.FilePath == "" {
			color.Yellow("  - スキップ: 'operation'または'file_path'が不正です。")
			continue
		}

		switch c.Operation {
		case "create":
			if _, err := os.Stat(c.FilePath); err == nil {
				color.Yellow("  - 警告: 作成予定のファイル %s は既に存在するためスキップします。", c.FilePath)
				continue
			}
			if err := os.MkdirAll(filepath.Dir(c.FilePath), 0755); err != nil {
				color.Red("  ❌ [CREATE] %s の処理中にエラーが発生しました: %v", c.FilePath, err)
				continue
			}
			if err := os.WriteFile(c.FilePath, []byte(c.Content), 0644); err != nil {
				color.Red("  ❌ [CREATE] %s の処理中にエラーが発生しました: %v", c.FilePath, err)
				continue
			}
			color.Green("  ✅ [CREATE] %s を作成しました。", c.FilePath)

		case "update":
			if _, err := os.Stat(c.FilePath); os.IsNotExist(err) {
				color.Yellow("  - 警告: 更新予定のファイル %s が見つからないため新規作成します。", c.FilePath)
			}
			if err := os.MkdirAll(filepath.Dir(c.FilePath), 0755); err != nil {
				color.Red("  ❌ [UPDATE] %s の処理中にエラーが発生しました: %v", c.FilePath, err)
				continue
			}
			if err := os.WriteFile(c.FilePath, []byte(c.Content), 0644); err != nil {
				color.Red("  ❌ [UPDATE] %s の処理中にエラーが発生しました: %v", c.FilePath, err)
				continue
			}
			color.Green("  ✅ [UPDATE] %s を更新しました。", c.FilePath)

		case "delete":
			if _, err := os.Stat(c.FilePath); os.IsNotExist(err) {
				color.Yellow("  - 警告: 削除予定のファイル %s は存在しません。", c.FilePath)
				continue
			}
			if err := os.Remove(c.FilePath); err != nil {
				color.Red("  ❌ [DELETE] %s の処理中にエラーが発生しました: %v", c.FilePath, err)
				continue
			}
			color.Green("  ✅ [DELETE] %s を削除しました。", c.FilePath)

		default:
			color.Yellow("  - 警告: 未知の操作 '%s' のためスキップします。", c.Operation)
		}
	}

	color.Green("\nパッチの適用が完了しました。")
	return nil
}

// extractJSON は ```json ... ``` ブロックからJSON文字列を抽出する
func extractJSON(content string) string {
	re := regexp.MustCompile("(?s)```json\\s*\\n(.*?)\\n```")
	match := re.FindStringSubmatch(content)
	if match != nil {
		return match[1]
	}
	return content
}

// findLatestInputFile は .promp-in/ 内の最新のファイルパスを返す
func findLatestInputFile() (string, error) {
	if _, err := os.Stat(inputDir); os.IsNotExist(err) {
		return "", fmt.Errorf("'%s' ディレクトリが見つかりません", inputDir)
	}

	entries, err := os.ReadDir(inputDir)
	if err != nil {
		return "", err
	}

	var inFiles []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, "in-") && strings.HasSuffix(name, ".txt") {
			inFiles = append(inFiles, filepath.Join(inputDir, name))
		}
	}

	if len(inFiles) == 0 {
		return "", fmt.Errorf("'%s' 内に適用対象のファイルが見つかりません", inputDir)
	}

	// 降順でソートして最新ファイルを取得（タイムスタンプ形式のため文字列ソートで正確）
	sort.Sort(sort.Reverse(sort.StringSlice(inFiles)))
	return inFiles[0], nil
}
