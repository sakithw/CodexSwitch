package update

import (
	"regexp"
	"strings"
)

const Version = "v0.10.0-dev"

// Provision only the reviewed production public key (32 bytes, lowercase hex).
const PublicKey = ""

var semver = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func numeric(s string) bool { return strings.Trim(s, "0123456789") == "" }
func parse(v string) []string {
	m := semver.FindStringSubmatch(v)
	if m == nil {
		return nil
	}
	for _, id := range strings.Split(m[4], ".") {
		if len(id) > 1 && id[0] == '0' && numeric(id) {
			return nil
		}
	}
	return m
}
func Stable(v string) bool { p := parse(v); return p != nil && p[4] == "" }
func number(a, b string) int {
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}
func Compare(a, b string) (int, bool) {
	x, y := parse(a), parse(b)
	if x == nil || y == nil {
		return 0, false
	}
	for i := 1; i <= 3; i++ {
		if n := number(x[i], y[i]); n != 0 {
			return n, true
		}
	}
	if x[4] == "" || y[4] == "" {
		return strings.Compare(y[4], x[4]), true
	}
	left, right := strings.Split(x[4], "."), strings.Split(y[4], ".")
	for i := 0; i < min(len(left), len(right)); i++ {
		a, b := left[i], right[i]
		if a == b {
			continue
		}
		if numeric(a) {
			if numeric(b) {
				return number(a, b), true
			}
			return -1, true
		}
		if numeric(b) {
			return 1, true
		}
		return strings.Compare(a, b), true
	}
	return len(left) - len(right), true
}
func newer(v, current string) bool { n, ok := Compare(v, current); return ok && n > 0 && Stable(v) }
