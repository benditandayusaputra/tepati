package kernel

import "math"

const (
	nearMeters        = 150
	midMeters         = 500
	earthRadiusMeters = 6371000
	degreesHalfCircle = 180
	BucketNear        = "NEAR"
	BucketMid         = "MID"
	BucketFar         = "FAR"
	BucketUnknown     = "UNKNOWN"
)

type Point struct {
	Latitude  float64
	Longitude float64
}

func DistanceBucket(from, to *Point) string {
	if from == nil || to == nil {
		return BucketUnknown
	}
	meters := haversineMeters(*from, *to)
	switch {
	case meters <= nearMeters:
		return BucketNear
	case meters <= midMeters:
		return BucketMid
	}
	return BucketFar
}

func haversineMeters(a, b Point) float64 {
	toRadians := func(degrees float64) float64 { return degrees * math.Pi / degreesHalfCircle }
	latitudeDelta, longitudeDelta := toRadians(b.Latitude-a.Latitude), toRadians(b.Longitude-a.Longitude)
	sinLat, sinLng := math.Sin(latitudeDelta/2), math.Sin(longitudeDelta/2)
	h := sinLat*sinLat + math.Cos(toRadians(a.Latitude))*math.Cos(toRadians(b.Latitude))*sinLng*sinLng
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(h))
}
