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
			answer:  "186276",
		},
		{
			name:    "Quiz",
			file:    "input.txt",
			testing: false,
			answer:  "43117448",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.answer, run(c.file, c.testing))
		})
	}
}
