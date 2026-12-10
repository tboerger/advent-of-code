package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	for _, c := range []struct {
		name    string
		file    string
		testing bool
		answer  string
	}{
		{
			name:    "Test1",
			file:    "test1.txt",
			testing: true,
			answer:  "16",
		},
		{
			name:    "Test2",
			file:    "test2.txt",
			testing: true,
			answer:  "11",
		},
		{
			name:    "Test3",
			file:    "test3.txt",
			testing: true,
			answer:  "30",
		},
		{
			name:    "Test4",
			file:    "test4.txt",
			testing: true,
			answer:  "35",
		},
		// {
		// 	name:    "Quiz",
		// 	file:    "input.txt",
		// 	testing: false,
		// 	answer:  "3963",
		// },
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.answer, run(c.file, c.testing))
		})
	}
}
