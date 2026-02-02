package statistics

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

type GitStatistics struct {
	mu           sync.Mutex
	ShaAuthor    map[string]string
	UseCommitter bool
	Revision     string
	Statistics   map[string]Stat
}

type Stat struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func (g *GitStatistics) ParseFile(blame []string, path, fileName string) {
	authorsInFiles := make(map[string]struct{})
	var currentSHA string

	if len(blame) == 0 || (len(blame) == 1 && strings.TrimSpace(blame[0]) == "") {
		g.emptyBlame(path, fileName, authorsInFiles, g.UseCommitter)
		return
	}

	for i := 0; i < len(blame); i++ {
		arrStr := strings.Split(blame[i], " ")

		if len(arrStr) == 4 && len(arrStr[0]) == 40 {
			currentSHA = arrStr[0]
			continue
		}

		if !g.UseCommitter {
			if strings.HasPrefix(blame[i], "author ") {
				author := g.addAuthor(blame[i], "author ")
				g.countFiles(author, authorsInFiles)
				g.countCommits(currentSHA, author)
				continue
			}
		} else {
			if strings.HasPrefix(blame[i], "committer ") {
				author := g.addAuthor(blame[i], "committer ")
				g.countFiles(author, authorsInFiles)
				g.countCommits(currentSHA, author)
				continue
			}
		}

		if strings.HasPrefix(blame[i], "\t") {
			g.mu.Lock()
			author, ok := g.ShaAuthor[currentSHA]
			if !ok {
				g.mu.Unlock()
				continue
			}
			st := g.Statistics[author]
			st.Lines++
			g.Statistics[author] = st
			g.mu.Unlock()
		}
	}
}

func (g *GitStatistics) addAuthor(str, prefix string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	author := parseAuthorName(str, prefix)

	if _, ok := g.Statistics[author]; !ok {
		statAuth := Stat{Name: author}
		g.Statistics[author] = statAuth
	}

	return author
}

func parseAuthorName(str, prefix string) string {
	return strings.TrimPrefix(str, prefix)
}

func (g *GitStatistics) countCommits(sha string, author string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	st := g.Statistics[author]
	if _, ok := g.ShaAuthor[sha]; !ok {
		g.ShaAuthor[sha] = author
		st.Commits++
	}
	g.Statistics[author] = st
}

func (g *GitStatistics) countFiles(author string, authorsInFiles map[string]struct{}) {
	if _, ok := authorsInFiles[author]; !ok {
		g.mu.Lock()
		defer g.mu.Unlock()
		st := g.Statistics[author]
		st.Files++
		g.Statistics[author] = st

		authorsInFiles[author] = struct{}{}
	}
}

func (g *GitStatistics) emptyBlame(path, fileName string, authorsInFiles map[string]struct{}, useCommitter bool) {
	var format string
	if useCommitter {
		format = "--format=%cn"
	} else {
		format = "--format=%an"
	}

	cmdAuthor := exec.Command("git", "-C", path, "log", "-1", g.Revision, format, "--", fileName)
	cmdSHA := exec.Command("git", "-C", path, "log", "-1", g.Revision, "--format=%H", "--", fileName)
	outputAuthor, err := cmdAuthor.Output()
	if err != nil {
		os.Exit(1)
	}

	outputSHA, err := cmdSHA.Output()
	if err != nil {
		os.Exit(1)
	}

	author := strings.TrimRight(string(outputAuthor), "\n")
	SHA := strings.TrimRight(string(outputSHA), "\n")

	g.addAuthor(author, "")
	g.countFiles(author, authorsInFiles)
	g.countCommits(SHA, author)
}
