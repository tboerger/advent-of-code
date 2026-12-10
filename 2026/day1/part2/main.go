package main

import (
	"cmp"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"

	"github.com/tboerger/advent-of-code/pkg"
)

func main() {
	pkg.Start("input.txt", run)
}

func run(file string, testing bool) string {
	var (
		result = 0
		parts  = make(map[int]int)
	)

	pkg.Parse(file, func(rows []string) {
		for _, row := range rows {
			val, _ := strconv.Atoi(row)

			if value, ok := parts[val]; ok {
				parts[val] = value + 1
			} else {
				parts[val] = 1
			}
		}

		slog.Info(fmt.Sprintf("%+v", parts))

		keys := slices.SortedFunc(maps.Keys(parts), func(a, b int) int {
			return cmp.Compare(parts[b], parts[a]) // descending
		})

		slog.Info(fmt.Sprintf("%+v", keys[len(keys)-3:len(keys)]))

		for _, key := range keys[len(keys)-3 : len(keys)] {
			if result == 0 {
				result = key
			} else {
				result = result * key
			}

			slog.Info(fmt.Sprintf("%d", result))
		}
	})

	return strconv.Itoa(result)
}
