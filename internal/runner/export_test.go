package runner

import "time"

func SetNow(r *Runner, now func() time.Time) {
	r.now = now
}
