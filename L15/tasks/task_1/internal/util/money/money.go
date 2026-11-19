package money

type Amount int64

const (
	centsPerUnit = 100
	Max          = Amount(10_000_000 * centsPerUnit)
)
