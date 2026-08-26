package pos

type Geometry struct {
	Start   float64
	Spacing float64
	Lines   int
}

func (s *Service) Geometry(start, spacing float64, lines int) []float64 {
	out := make([]float64, 0, lines)
	for i := 0; i < lines; i++ {
		out = append(out, start+float64(i)*spacing)
	}
	return out
}

func (s *Service) LineOrigin(line int, spacing float64) float64 {
	if line < 0 {
		return 0
	}
	return float64(line) * spacing
}
