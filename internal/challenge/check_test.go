package challenge_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/challenge"
	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
)

var colour = challenge.Build{Display: lc3.ColourDisplay}

func solution(t *testing.T, name string) string {
	t.Helper()

	source, err := os.ReadFile("testdata/" + name + ".asm")
	if err != nil {
		t.Fatal(err)
	}

	return string(source)
}

func check(t *testing.T, id, source string, b challenge.Build) challenge.Report {
	t.Helper()

	c, err := challenge.Find(id)
	if err != nil {
		t.Fatal(err)
	}

	report, err := challenge.Check(c, source, b)
	if err != nil {
		t.Fatal(err)
	}

	return report
}

func TestReferenceSolutionsPass(t *testing.T) {
	all, err := challenge.All()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range all {
		t.Run(c.ID, func(t *testing.T) {
			report := check(t, c.ID, solution(t, c.ID), colour)

			for i, r := range report.Cases {
				if !r.Passed {
					t.Errorf("case %d (%q): got %q, want %q, error %q", i+1, r.Input, r.Got, r.Expected, r.Error)
				}
			}

			if !report.Passed {
				t.Fatal("report not passed")
			}
		})
	}
}

func TestWrongSolutionsFail(t *testing.T) {
	all, err := challenge.All()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range all {
		t.Run(c.ID, func(t *testing.T) {
			if check(t, c.ID, solution(t, c.ID+"-wrong"), colour).Passed {
				t.Fatal("a wrong solution passed")
			}
		})
	}
}

func TestStarterCodeFails(t *testing.T) {
	all, err := challenge.All()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range all {
		if check(t, c.ID, c.Starter, colour).Passed {
			t.Errorf("%s: the starter passes without any work", c.ID)
		}
	}
}

func TestFailuresSayWhatWentWrong(t *testing.T) {
	r := check(t, "two-lines", solution(t, "two-lines-wrong"), colour).Cases[0]
	if r.Got != "Hello, World!" || r.Expected != "Hello,\nWorld!" || r.Error != "" {
		t.Errorf("result %+v", r)
	}

	r = check(t, "two-lines", ".ORIG x3000\nLOOP BR LOOP\n.END", colour).Cases[0]
	if !strings.Contains(r.Error, "did not halt within 2000000 instructions") {
		t.Errorf("an endless loop: %+v", r)
	}

	r = check(t, "add-digits", ".ORIG x3000\nGETC\nGETC\nGETC\nHALT\n.END", colour).Cases[0]
	if !strings.Contains(r.Error, "waited for another key") {
		t.Errorf("reading past the input: %+v", r)
	}

	r = check(t, "two-lines", ".ORIG x3000\n.FILL xD000\n.END", colour).Cases[0]
	if !strings.Contains(r.Error, "stopped with an error") {
		t.Errorf("an illegal instruction: %+v", r)
	}

	r = check(t, "red-square", solution(t, "red-square-wrong"), colour).Cases[0]
	if !strings.Contains(r.Got, "19 wrong pixels") {
		t.Errorf("a 9x9 square: %+v", r)
	}
}

func TestAssemblyErrorsAreReturned(t *testing.T) {
	c, err := challenge.Find("two-lines")
	if err != nil {
		t.Fatal(err)
	}

	_, err = challenge.Check(c, ".ORIG x3000\nADD R9, R0, R0\n.END", colour)

	var errs asm.Errors
	if !errors.As(err, &errs) || errs[0].Line != 2 {
		t.Fatalf("error %v, want assembly errors on line 2", err)
	}
}

func TestChecksRunOnTheInstalledParts(t *testing.T) {
	square := solution(t, "red-square")

	r := check(t, "red-square", square, challenge.Build{Display: lc3.TextDisplay}).Cases[0]
	if r.Passed || !strings.Contains(r.Error, "needs a monitor with pixels") {
		t.Errorf("on a text terminal: %+v", r)
	}

	if !check(t, "red-square", square, challenge.Build{Display: lc3.MonoDisplay}).Passed {
		t.Error("a mono screen fails the square")
	}

	big := strings.Replace(solution(t, "two-lines"), "        .END", "        .BLKW x1000\n        .END", 1)

	r = check(t, "two-lines", big, challenge.Build{RAMWords: 4096, Display: lc3.TextDisplay}).Cases[0]
	if !strings.Contains(r.Error, "does not fit") {
		t.Errorf("a program bigger than the RAM: %+v", r)
	}

	if !check(t, "two-lines", big, colour).Passed {
		t.Error("the same program fails with all the RAM")
	}

	inOS := strings.Replace(big, ".ORIG x3000", ".ORIG x1000", 1)

	r = check(t, "two-lines", inOS, challenge.Build{RAMWords: 4096, Display: lc3.TextDisplay}).Cases[0]
	if r.Passed || !strings.Contains(r.Error, "outside user RAM") {
		t.Errorf("a program moved into the OS area to dodge the RAM limit: %+v", r)
	}
}
