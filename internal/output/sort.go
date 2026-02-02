package output

import (
	"fmt"
	"gitfame/internal/statistics"
	"os"
	"sort"
)

func SortStat(mapStat map[string]statistics.Stat, sortValue string) []statistics.Stat {
	switch sortValue {
	case "lines":
		return sortStatByLinesDefault(mapStat)
	case "commits":
		return sortStatByCommits(mapStat)
	case "files":
		return sortStatByFiles(mapStat)
	default:
		fmt.Printf("bad sort order: %s", sortValue)
		os.Exit(1)
	}
	return nil
}

func sortStatByLinesDefault(mapStat map[string]statistics.Stat) []statistics.Stat {
	sortStat := make([]statistics.Stat, 0)

	for _, v := range mapStat {
		sortStat = append(sortStat, v)
	}

	sort.Slice(sortStat, func(i, j int) bool {
		if sortStat[i].Lines != sortStat[j].Lines {
			return sortStat[i].Lines > sortStat[j].Lines
		}

		if sortStat[i].Commits != sortStat[j].Commits {
			return sortStat[i].Commits > sortStat[j].Commits
		}

		if sortStat[i].Files != sortStat[j].Files {
			return sortStat[i].Files > sortStat[j].Files
		}

		return sortStat[i].Name < sortStat[j].Name
	})

	return sortStat
}

func sortStatByCommits(mapStat map[string]statistics.Stat) []statistics.Stat {
	sortStat := make([]statistics.Stat, 0)

	for _, v := range mapStat {
		sortStat = append(sortStat, v)
	}

	sort.Slice(sortStat, func(i, j int) bool {
		if sortStat[i].Commits != sortStat[j].Commits {
			return sortStat[i].Commits > sortStat[j].Commits
		}

		if sortStat[i].Lines != sortStat[j].Lines {
			return sortStat[i].Lines > sortStat[j].Lines
		}

		if sortStat[i].Files != sortStat[j].Files {
			return sortStat[i].Files > sortStat[j].Files
		}

		return sortStat[i].Name < sortStat[j].Name
	})

	return sortStat
}

func sortStatByFiles(mapStat map[string]statistics.Stat) []statistics.Stat {
	sortStat := make([]statistics.Stat, 0)

	for _, v := range mapStat {
		sortStat = append(sortStat, v)
	}

	sort.Slice(sortStat, func(i, j int) bool {
		if sortStat[i].Files != sortStat[j].Files {
			return sortStat[i].Files > sortStat[j].Files
		}

		if sortStat[i].Lines != sortStat[j].Lines {
			return sortStat[i].Lines > sortStat[j].Lines
		}

		if sortStat[i].Commits != sortStat[j].Commits {
			return sortStat[i].Commits > sortStat[j].Commits
		}

		return sortStat[i].Name < sortStat[j].Name
	})

	return sortStat
}
