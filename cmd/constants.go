package cmd

import _ "embed"

// テンプレートファイルをバイナリに埋め込む
//
//go:embed templates/json_diff_rule.txt
var jsonDiffRule string

//go:embed templates/default.txt
var defaultTemplateContent string

//go:embed templates/spec.txt
var specTemplateContent string

const (
	templateDir   = ".promp-template"
	inputDir      = ".promp-in"
	outputDir     = ".promp-out"
	gitignoreFile = ".gitignore"
)

// gitignoreに追記する内容
const gitignoreContent = "\n# for promp\n.promp-out\n.promp-in\n"
