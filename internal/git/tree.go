package git

import (
	_ "embed"
	"encoding/json"
	"gitfame/configs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type TreeFlags struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Extensions   []string
	Languages    []string
	Exclude      []string
	RestrictTo   []string
}

type LangExtension struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

func ParseGitTree(gt TreeFlags) []string {
	cmd := exec.Command("git", "-C", gt.Repository, "ls-tree", "-r", "--name-only", gt.Revision)
	changedFilesMap := make(map[string]struct{})

	output, err := cmd.Output()
	if err != nil {
		os.Exit(1)
	}
	changedFiles := strings.Split(string(output), "\n")
	changedFiles = slices.DeleteFunc(changedFiles, func(s string) bool {
		return strings.TrimSpace(s) == ""
	})

	for _, file := range changedFiles {
		changedFilesMap[file] = struct{}{}
	}

	if len(gt.RestrictTo) > 0 {
		changedFiles = restrictToFiles(gt.RestrictTo, changedFiles)
	}

	if len(gt.Exclude) > 0 {
		changedFiles = excludeFiles(gt.Exclude, changedFiles)
	}

	if len(gt.Extensions) > 0 {
		changedFiles = extensionsExt(gt.Extensions, changedFiles)
	}

	if len(gt.Languages) > 0 {
		changedFiles = languageExt(gt.Languages, changedFiles)
	}
	return changedFiles
}

func excludeFiles(exclude, changedFiles []string) []string {
	res := make([]string, 0)
	for _, file := range changedFiles {
		isExclude := false
		for _, exc := range exclude {
			ok, err := filepath.Match(exc, file)
			if err != nil {
				os.Exit(1)
			}
			if ok {
				isExclude = true
				break
			}
		}
		if !isExclude {
			res = append(res, file)
		}
	}
	return res
}

func restrictToFiles(restrictTo, changedFiles []string) []string {
	res := make([]string, 0)
	for _, file := range changedFiles {
		for _, exc := range restrictTo {
			ok, err := filepath.Match(exc, file)
			if err != nil {
				os.Exit(1)
			}
			if ok {
				res = append(res, file)
				break
			}
		}
	}
	return res
}

func extensionsExt(extensions []string, changedFiles []string) []string {
	res := make([]string, 0)
	extensionMap := make(map[string]struct{})

	for _, ext := range extensions {
		extensionMap[ext] = struct{}{}
	}

	for _, file := range changedFiles {
		ext := filepath.Ext(file)
		if _, ok := extensionMap[ext]; ok {
			res = append(res, file)
		}
	}
	return res
}

func languageExt(languages []string, changedFiles []string) []string {
	res := make([]string, 0)
	necessaryExt := make(map[string]struct{})

	var languageExtArr []LangExtension
	err := json.Unmarshal(configs.LanguageExtensions, &languageExtArr)
	if err != nil {
		os.Exit(1)
	}

	languageExtMap := make(map[string][]string)
	for _, val := range languageExtArr {
		name := strings.ToLower(val.Name)
		languageExtMap[name] = val.Extensions
	}
	for _, lang := range languages {
		lang = strings.ToLower(lang)
		if _, ok := languageExtMap[lang]; ok {
			for _, ext := range languageExtMap[lang] {
				necessaryExt[ext] = struct{}{}
			}
		}
	}

	for _, file := range changedFiles {
		ext := filepath.Ext(file)
		if _, ok := necessaryExt[ext]; ok {
			res = append(res, file)
		}
	}
	return res
}
