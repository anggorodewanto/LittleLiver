package labextract

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// dayFirstDateRe matches a fully numeric day-first date such as 02/12/2026,
// 2-12-26, or 12.02.2026. Year-first formats do not match because the first
// component is limited to two digits.
var dayFirstDateRe = regexp.MustCompile(`^(\d{1,2})[/.\-](\d{1,2})[/.\-](\d{4}|\d{2})$`)

// NormalizeDayFirstDate converts a date printed on an Indonesian document to
// YYYY-MM-DD. Indonesian reports print the day before the month, so
// "02/12/2026" means 2 December 2026.
//
// If raw is not a valid fully numeric day-first date (for example a year-first
// format, a text month like "02 Des 2026", or an impossible date like
// 31/02/2026), fallback is returned unchanged.
func NormalizeDayFirstDate(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	m := dayFirstDateRe.FindStringSubmatch(trimmed)
	if m == nil {
		return fallback
	}

	day, err := strconv.Atoi(m[1])
	if err != nil {
		return fallback
	}
	month, err := strconv.Atoi(m[2])
	if err != nil {
		return fallback
	}
	year, err := strconv.Atoi(m[3])
	if err != nil {
		return fallback
	}
	if len(m[3]) == 2 {
		year += 2000
	}

	// time.Date normalizes out-of-range values (e.g. 31 February rolls into
	// March), so compare the round-tripped components to reject them.
	parsed := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if parsed.Year() != year || int(parsed.Month()) != month || parsed.Day() != day {
		return fallback
	}

	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}
