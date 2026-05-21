package arrowio

import "time"

// parseRFC3339 принимает строки в любом из распространённых форматов:
// RFC3339 / RFC3339Nano / "2006-01-02T15:04:05Z" — всё это умеет встроенный
// time.Parse(time.RFC3339Nano).
func parseRFC3339(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}
