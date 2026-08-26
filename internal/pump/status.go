package pump

type View struct {
	Running   bool
	Depth     int
	Persisted bool
	PersistAt int64
	Revision  int
	Slope     float64
	Base      float64
}
