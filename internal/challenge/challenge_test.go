package challenge_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/challenge"
)

func TestChallengesLoad(t *testing.T) {
	all, err := challenge.All()
	if err != nil {
		t.Fatal(err)
	}

	if len(all) < 5 || len(all) > 6 {
		t.Fatalf("%d challenges, want 5-6", len(all))
	}

	for _, c := range all {
		if !strings.Contains(c.Starter, ".ORIG") {
			t.Errorf("%s: starter %q is not a program", c.ID, c.Starter)
		}
	}

	if _, err := challenge.Find("nope"); err == nil {
		t.Fatal("found a challenge that does not exist")
	}
}

const starter = ".ORIG x3000\nHALT\n.END"

func parse(raw string) error {
	_, err := challenge.Parse([]byte(raw), func(id string) ([]byte, error) {
		if id == "nostarter" {
			return nil, errors.New("missing")
		}

		if id == "broken" {
			return []byte(".ORIG x3000\nADD R9, R0, R0\n.END"), nil
		}

		return []byte(starter), nil
	})

	return err
}

func TestParseRejectsBadChallenges(t *testing.T) {
	const out = `"cases":[{"output":"x"}]`

	for _, tc := range []struct{ json, want string }{
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":1,` + out + `},{"id":"a","title":"A","task":"t","reward":1,` + out + `}]}`, "listed twice"},
		{`{"challenges":[{"id":"a","task":"t","reward":1,` + out + `}]}`, "needs an id, a title and a task"},
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":0,` + out + `}]}`, "reward 0"},
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":1,"cases":[]}]}`, "at least one case"},
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":1,"cases":[{"input":"x"}]}]}`, "either the output or a square"},
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":1,"cases":[{"square":{"x":120,"y":0,"size":10,"colour":1}}]}]}`, "off the screen"},
		{`{"challenges":[{"id":"nostarter","title":"A","task":"t","reward":1,` + out + `}]}`, "has no starter"},
		{`{"challenges":[{"id":"broken","title":"A","task":"t","reward":1,` + out + `}]}`, "starter"},
		{`{"challenges":[{"id":"a","title":"A","task":"t","reward":1,"bonus":5,` + out + `}]}`, "unknown field"},
	} {
		err := parse(tc.json)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.json, err, tc.want)
		}
	}
}
