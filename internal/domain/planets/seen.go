package planets

// What is seen from the middle of the Earth, beside the Earth's equator of 2000,
// so many days after the first day held began in universal time.

// Moon is where the Moon is.
func (s *System) Moon(days float64) Vec { return s.moon.at(days + ahead/secondsPerDay) }

// Sun is where the Sun is.
func (s *System) Sun(days float64) Vec {
	return Vec{}.From(s.series[Earth].at(days + ahead/secondsPerDay))
}

// Seen is where a planet is seen: where it was when the light now here left it.
func (s *System) Seen(b Body, days float64) Vec {
	const rounds = 3 // after which the time its light took changes no more
	now := days + ahead/secondsPerDay
	here := s.series[Earth].at(now)
	var at Vec
	took := 0.0
	for range rounds {
		at = s.series[b].at(now - took).From(here)
		took = at.To(Vec{}) / Light / secondsPerDay
	}
	return at
}
