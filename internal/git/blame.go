package git

import (
	"gitfame/internal/statistics"
	"os"
	"os/exec"
	"strings"
	"sync"
)

func ParseGitBlame(tg TreeFlags) map[string]statistics.Stat {
	wg := sync.WaitGroup{}
	git := statistics.GitStatistics{
		ShaAuthor:    make(map[string]string),
		UseCommitter: tg.UseCommitter,
		Revision:     tg.Revision,
		Statistics:   make(map[string]statistics.Stat),
	}

	files := ParseGitTree(tg)
	for _, fileName := range files {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gitBlameFile(&git, tg.Repository, fileName)
		}()
	}
	wg.Wait()
	return git.Statistics
}

func gitBlameFile(git *statistics.GitStatistics, path, fileName string) {
	cmd := exec.Command("git", "-C", path, "blame", git.Revision, "--porcelain", "--", fileName)

	output, err := cmd.Output()
	if err != nil {
		os.Exit(1)
	}
	arrOutput := strings.Split(string(output), "\n")
	git.ParseFile(arrOutput, path, fileName)
}
