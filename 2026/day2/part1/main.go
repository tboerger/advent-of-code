package main

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/tboerger/advent-of-code/pkg"
)

func main() {
	pkg.Start("input.txt", run)
}

func run(file string, testing bool) string {
	var (
		result  = 0
		next    = 1
		program = ""
		way     = strings.Repeat("roygbv", 1000)
	)

	pkg.Parse(file, func(rows []string) {
		for _, row := range rows {
			program = program + row
		}

		slog.Info("", "program", program)

		for _, char := range program {
			for _, needle := range way[next:] {
				slog.Info("", "char", string(char), "needle", string(needle), "next", next)
				result++
				next++

				if char == needle {
					break
				}
			}

			slog.Info("", "result", strconv.Itoa(result))
		}
	})

	return strconv.Itoa(result)
}
