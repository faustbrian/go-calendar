// Package timezone converts between civil local values and instants using
// explicit locations and deterministic gap/fold policies. Use LoadLocation and
// Resolve/FromInstant; no timezone database is bundled or updated here. Runtime
// tzdata (and an explicitly requested Local location) remains deployment-owned.
// Values/locations support concurrent reads; no worker, IO deadline or location
// lifecycle is owned. Resolution samples nearby offsets, not an exhaustive
// transition proof for every arbitrary caller-created location.
package timezone

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	calendar "github.com/faustbrian/go-calendar/v2"
)

var (
	// ErrInvalidLocalTime identifies invalid date or time-of-day components.
	ErrInvalidLocalTime = errors.New("calendar/timezone: invalid local time")
	// ErrInvalidLocation identifies a nil location.
	ErrInvalidLocation = errors.New("calendar/timezone: explicit location required")
	// ErrNonexistent identifies a local value in a timezone gap.
	ErrNonexistent = errors.New("calendar/timezone: nonexistent local time")
	// ErrAmbiguous identifies a local value in a timezone fold.
	ErrAmbiguous = errors.New("calendar/timezone: ambiguous local time")
	// ErrOffsetMismatch identifies an explicit offset with no matching occurrence.
	ErrOffsetMismatch = errors.New("calendar/timezone: offset does not match")
	// ErrInvalidZone identifies an invalid, missing, or oversized IANA name.
	ErrInvalidZone = errors.New("calendar/timezone: invalid IANA zone")
)

// MaxZoneNameBytes bounds IANA timezone identifiers before database lookup.
const MaxZoneNameBytes = 255

// Resolution selects the built-in Choice or MatchOffset policies. Use these
// values directly; unknown promoted implementations are rejected when inspected,
// and typed-nil pointers may panic when invoking the private marker method.
type Resolution interface{ resolution() }

// Choice selects behavior for ordinary, ambiguous, and nonexistent local time.
type Choice uint8

const (
	// Reject rejects gaps and folds.
	Reject Choice = iota + 1
	// Earlier selects the chronologically earlier occurrence of a fold.
	Earlier
	// Later selects the chronologically later occurrence of a fold.
	Later
)

func (Choice) resolution() {}

type offsetMatch struct{ seconds int }

func (offsetMatch) resolution() {}

// MatchOffset selects the fold occurrence with offsetSeconds east of UTC.
func MatchOffset(offsetSeconds int) Resolution { return offsetMatch{seconds: offsetSeconds} }

// LoadLocation validates a bounded IANA name before delegating transition
// calculation to time.LoadLocation. UTC/Local special names are accepted; Local
// can depend on process environment. Loader causes are replaced by ErrInvalidZone
// without exposing input. Admission bounds name bytes, not database-loader work.
func LoadLocation(name string) (*time.Location, error) {
	return loadLocation(name, time.LoadLocation)
}

// loadLocation owns admission before the loader can access timezone data.
func loadLocation(name string, loader func(string) (*time.Location, error)) (*time.Location, error) {
	if name == "" || len(name) > MaxZoneNameBytes || !utf8.ValidString(name) || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return nil, ErrInvalidZone
	}
	for _, segment := range strings.Split(name, "/") {
		if slices.Contains([]string{"", ".", ".."}, segment) {
			return nil, ErrInvalidZone
		}
	}
	location, err := loader(name)
	if err != nil {
		return nil, ErrInvalidZone
	}
	return location, nil
}

// LocalDateTime is an immutable civil date plus local time-of-day. It contains
// neither a timezone nor an offset.
type LocalDateTime struct {
	date       calendar.Date
	hour       uint8
	minute     uint8
	second     uint8
	nanosecond uint32
}

// NewLocalDateTime validates and constructs a LocalDateTime.
func NewLocalDateTime(date calendar.Date, hour, minute, second, nanosecond int) (LocalDateTime, error) {
	if !allTrue(
		date.IsValid(),
		validIntegerRange(hour, 0, 23),
		validIntegerRange(minute, 0, 59),
		validIntegerRange(second, 0, 59),
		validIntegerRange(nanosecond, 0, 999_999_999),
	) {
		return LocalDateTime{}, ErrInvalidLocalTime
	}
	// #nosec G115 -- validation above bounds all converted values to their target widths.
	return LocalDateTime{date: date, hour: uint8(hour), minute: uint8(minute), second: uint8(second), nanosecond: uint32(nanosecond)}, nil
}

// MustLocalDateTime is NewLocalDateTime but panics for invalid components.
func MustLocalDateTime(date calendar.Date, hour, minute, second, nanosecond int) LocalDateTime {
	local, err := NewLocalDateTime(date, hour, minute, second, nanosecond)
	if err != nil {
		panic(err) //glippy:ignore-line lifecycle/no-process-control -- documented Must constructor: panics on invalid input by contract, for constants and fixtures
	}
	return local
}

// Date returns the civil date.
func (l LocalDateTime) Date() calendar.Date { return l.date }

// Hour returns the hour from 0 through 23.
func (l LocalDateTime) Hour() int { return int(l.hour) }

// Minute returns the minute from 0 through 59.
func (l LocalDateTime) Minute() int { return int(l.minute) }

// Second returns the second from 0 through 59.
func (l LocalDateTime) Second() int { return int(l.second) }

// Nanosecond returns the nanosecond from 0 through 999,999,999.
func (l LocalDateTime) Nanosecond() int { return int(l.nanosecond) }

// IsValid reports whether l contains valid components.
func (l LocalDateTime) IsValid() bool {
	_, err := NewLocalDateTime(l.date, l.Hour(), l.Minute(), l.Second(), l.Nanosecond())
	return err == nil
}

// Resolve maps local to an instant in loc according to policy. It enumerates
// verified occurrences instead of accepting time.Date's implicit gap/fold
// choice. It samples 145 hourly offsets across ±72h around UTC wall components,
// then verifies at most one candidate per distinct sampled offset. Gaps fail
// under every policy; MatchOffset applies even to an unambiguous occurrence.
// This is bounded enumeration work, not a total loader/heap/time guarantee.
func Resolve(local LocalDateTime, loc *time.Location, policy Resolution) (time.Time, error) {
	if !local.IsValid() {
		return time.Time{}, ErrInvalidLocalTime
	}
	if loc == nil {
		return time.Time{}, ErrInvalidLocation
	}
	if policy == nil {
		return time.Time{}, fmt.Errorf("%w: nil resolution policy", ErrInvalidLocalTime)
	}
	policy.resolution()
	candidates := occurrences(local, loc)
	if len(candidates) == 0 {
		return time.Time{}, ErrNonexistent
	}
	if match, ok := policy.(offsetMatch); ok {
		for _, candidate := range candidates {
			_, offset := candidate.Zone()
			if offset == match.seconds {
				return candidate, nil
			}
		}
		return time.Time{}, ErrOffsetMismatch
	}
	choice, ok := policy.(Choice)
	if !ok {
		return time.Time{}, fmt.Errorf("%w: unknown resolution policy", ErrInvalidLocalTime)
	}
	if !validIntegerRange(int(choice), int(Reject), int(Later)) {
		return time.Time{}, fmt.Errorf("%w: unknown resolution policy", ErrInvalidLocalTime)
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	if choice == Earlier {
		return candidates[0], nil
	}
	if choice == Later {
		return candidates[len(candidates)-1], nil
	}
	return time.Time{}, ErrAmbiguous
}

// FromInstant converts instant to civil local components in loc.
func FromInstant(instant time.Time, loc *time.Location) (LocalDateTime, error) {
	if loc == nil {
		return LocalDateTime{}, ErrInvalidLocation
	}
	observed := instant.In(loc)
	date, err := calendar.NewDate(observed.Date())
	if err != nil {
		return LocalDateTime{}, err
	}
	return NewLocalDateTime(date, observed.Hour(), observed.Minute(), observed.Second(), observed.Nanosecond())
}

// DayRange returns the half-open instant range [start, next-day-start) for a
// civil date. It never fabricates an end-of-day local value. Both midnights must
// resolve under the same policy; skipped/ambiguous midnight can fail and the
// maximum supported date fails because its next civil day is not representable.
func DayRange(date calendar.Date, loc *time.Location, policy Resolution) (start, end time.Time, err error) {
	if !date.IsValid() {
		return time.Time{}, time.Time{}, calendar.ErrInvalidDate
	}
	next, err := date.AddDays(1)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, err = Resolve(MustLocalDateTime(date, 0, 0, 0, 0), loc, policy)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err = Resolve(MustLocalDateTime(next, 0, 0, 0, 0), loc, policy)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}

// Round-trip verification rejects implicit gap normalization from time.Date.
// The horizon/hourly sampling bounds work; it does not traverse every transition
// or prove completeness for a short-lived offset missing from the samples.
func occurrences(local LocalDateTime, loc *time.Location) []time.Time {
	wall := time.Date(local.Date().Year(), local.Date().Month(), local.Date().Day(), local.Hour(), local.Minute(), local.Second(), local.Nanosecond(), time.UTC)
	offsets := make(map[int]struct{}, 4)
	probe := wall.Add(-72 * time.Hour)
	for range 145 {
		_, offset := probe.In(loc).Zone()
		offsets[offset] = struct{}{}
		probe = probe.Add(time.Hour)
	}
	candidates := make([]time.Time, 0, len(offsets))
	for offset := range offsets {
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(loc)
		if !sameWall(candidate, local) {
			continue
		}
		candidates = append(candidates, candidate)
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Before(candidates[j]) })
	return candidates
}

func sameWall(instant time.Time, local LocalDateTime) bool {
	year, month, day := instant.Date()
	return allTrue(
		year == local.Date().Year(),
		month == local.Date().Month(),
		day == local.Date().Day(),
		instant.Hour() == local.Hour(),
		instant.Minute() == local.Minute(),
		instant.Second() == local.Second(),
		instant.Nanosecond() == local.Nanosecond(),
	)
}

func allTrue(values ...bool) bool {
	return !slices.Contains(values, false)
}

func validIntegerRange(value, minimum, maximum int) bool {
	return allTrue(cmp.Compare(value, minimum) != -1, cmp.Compare(value, maximum) != 1)
}
