package kernel

const (
	toleranceUnits   = 2
	tolerancePercent = 10
	percentBase      = 100
)

func IsWithinTolerance(difference, recorded int) bool {
	if difference < 0 {
		difference = -difference
	}
	return difference <= toleranceUnits || difference*percentBase <= recorded*tolerancePercent
}
