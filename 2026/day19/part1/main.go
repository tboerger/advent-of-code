package main

import (
	"log/slog"
	"strconv"

	"github.com/tboerger/advent-of-code/pkg"
)

func main() {
	pkg.Start("input.txt", run)
}

func run(file string, testing bool) string {
	var (
		result = 0
	)

	pkg.Parse(file, func(rows []string) {
		for _, row := range rows {
			slog.Info(row)
		}
	})

	return strconv.Itoa(result)
}
