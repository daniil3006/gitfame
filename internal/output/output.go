package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"gitfame/internal/git"
	"gitfame/internal/statistics"
	"os"
	"strconv"
	"text/tabwriter"
)

func Tabular(tg git.TreeFlags) {
	stat := git.ParseGitBlame(tg)
	sortStat := SortStat(stat, tg.OrderBy)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	_, err := fmt.Fprintf(w, "Name\tLines\tCommits\tFiles\n")
	if err != nil {
		os.Exit(1)
	}
	for _, v := range sortStat {
		_, err = fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", v.Name, v.Lines, v.Commits, v.Files)
		if err != nil {
			os.Exit(1)
		}
	}
	err = w.Flush()
	if err != nil {
		os.Exit(1)
	}
}

func CSV(tg git.TreeFlags) {
	stat := git.ParseGitBlame(tg)
	sortStat := SortStat(stat, tg.OrderBy)

	w := csv.NewWriter(os.Stdout)
	res := arrStatToTwoDimensional(sortStat)

	for _, v := range res {
		if err := w.Write(v); err != nil {
			os.Exit(1)
		}
	}
	w.Flush()
}

func JSON(tg git.TreeFlags) {
	stat := git.ParseGitBlame(tg)
	sortStat := SortStat(stat, tg.OrderBy)

	data, err := json.Marshal(sortStat)
	if err != nil {
		os.Exit(1)
	}
	JSONData := string(data)
	fmt.Println(JSONData)
}

func JSONLine(tg git.TreeFlags) {
	stat := git.ParseGitBlame(tg)
	sortStat := SortStat(stat, tg.OrderBy)

	for _, st := range sortStat {
		data, err := json.Marshal(st)
		if err != nil {
			continue
		}
		JSONLineData := string(data)
		fmt.Println(JSONLineData)
	}
}

func arrStatToTwoDimensional(stat []statistics.Stat) [][]string {
	res := make([][]string, 0)
	res = append(res, []string{"Name", "Lines", "Commits", "Files"})
	for _, v := range stat {
		subArr := make([]string, 0)
		name := v.Name
		lines := strconv.Itoa(v.Lines)
		commits := strconv.Itoa(v.Commits)
		files := strconv.Itoa(v.Files)
		subArr = append(subArr, name, lines, commits, files)

		res = append(res, subArr)
	}
	return res
}
