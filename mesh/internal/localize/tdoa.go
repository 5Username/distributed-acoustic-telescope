package localize

import (
	"math"
)

// NodePos is a 2D position in meters in a local frame.
type NodePos struct {
	ID string
	X  float64
	Y  float64
}

// Result of a minimal TDOA-style estimate.
// UncertaintyM is a residual-based proxy, not a calibrated confidence interval.
type Result struct {
	X            float64
	Y            float64
	UncertaintyM float64
	Residual     float64
	NodeCount    int
}

// Localize performs a simplified iterative least-squares TDOA solve.
// tdoaSeconds[i] is arrival time relative to the first node (seconds).
// c is propagation speed (m/s). No accuracy claims are made.
func Localize(nodes []NodePos, tdoaSeconds []float64, c float64) (Result, error) {
	n := len(nodes)
	if n < 3 || len(tdoaSeconds) != n {
		return Result{}, errNeedNodes
	}
	if c <= 0 {
		c = 343.0
	}

	// Initial guess: centroid
	x, y := 0.0, 0.0
	for _, p := range nodes {
		x += p.X
		y += p.Y
	}
	x /= float64(n)
	y /= float64(n)

	for iter := 0; iter < 25; iter++ {
		d := make([]float64, n)
		for i, p := range nodes {
			d[i] = math.Hypot(x-p.X, y-p.Y)
			if d[i] < 1e-3 {
				d[i] = 1e-3
			}
		}
		// Build Jacobian and residual for nodes 1..n-1
		var jtj00, jtj01, jtj11 float64
		var jtr0, jtr1 float64
		var resSum float64
		for i := 1; i < n; i++ {
			pred := (d[i] - d[0]) / c
			r := tdoaSeconds[i] - pred
			resSum += r * r
			// d(pred)/d(x,y)
			jx := (x-nodes[i].X)/(d[i]*c) - (x-nodes[0].X)/(d[0]*c)
			jy := (y-nodes[i].Y)/(d[i]*c) - (y-nodes[0].Y)/(d[0]*c)
			jtj00 += jx * jx
			jtj01 += jx * jy
			jtj11 += jy * jy
			jtr0 += jx * r
			jtr1 += jy * r
		}
		det := jtj00*jtj11 - jtj01*jtj01
		if math.Abs(det) < 1e-12 {
			break
		}
		dx := (jtj11*jtr0 - jtj01*jtr1) / det
		dy := (jtj00*jtr1 - jtj01*jtr0) / det
		x += dx
		y += dy
		if math.Hypot(dx, dy) < 1e-4 {
			break
		}
		_ = resSum
	}

	// Final residual
	d0 := math.Hypot(x-nodes[0].X, y-nodes[0].Y)
	if d0 < 1e-3 {
		d0 = 1e-3
	}
	var resSum float64
	for i := 1; i < n; i++ {
		di := math.Hypot(x-nodes[i].X, y-nodes[i].Y)
		if di < 1e-3 {
			di = 1e-3
		}
		pred := (di - d0) / c
		r := tdoaSeconds[i] - pred
		resSum += r * r
	}
	res := math.Sqrt(resSum / float64(n-1))
	unc := math.Max(5.0, res*c*3.0) // structural proxy only

	return Result{
		X:            x,
		Y:            y,
		UncertaintyM: unc,
		Residual:     res,
		NodeCount:    n,
	}, nil
}

var errNeedNodes = errString("need at least 3 nodes with matching tdoa")

type errString string

func (e errString) Error() string { return string(e) }
