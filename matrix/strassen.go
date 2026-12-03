package matrix

import (
	"fmt"
)

const threshold = 64

func nextPowerOfTwo(x int) int {
	p := 1
	for p < x {
		p *= 2
	}
	return p
}

func isPowerOfTwo(n int) bool {
	return n > 0 && (n&(n-1)) == 0
}

func StrassensAlgorithm(matrices []Matrix) (Matrix, error) {
	if len(matrices) != 2 {
		return Matrix{}, fmt.Errorf("expected 2 matrices, got %d", len(matrices))
	}

	a, b := matrices[0], matrices[1]
	if a.rows != a.cols || b.rows != b.cols || a.cols != b.rows {
		return Matrix{}, fmt.Errorf("matrices must be square and of equal size")
	}
	if a.rows < 2 || (a.rows&(a.rows-1)) != 0 {
		return Matrix{}, fmt.Errorf("matrix size %d must be a power of 2 >= 2", a.rows)
	}

	// Padding
	// Need a check if something is power of 2
	m, k, n := a.rows, a.cols, b.cols
	out, err := Zero(m, n)
	if err != nil {
		return Matrix{}, err
	}

	// If matrices are already a power of 2
	if m == k && k == n && m >= 2 && isPowerOfTwo(m) {
		strassenMultiply(a.asView(), b.asView(), out.asView())
		return out, nil
	}

	maxDim := max(m, k, n)
	paddedSize := max(2, nextPowerOfTwo(maxDim))

	aPad, err := Zero(paddedSize, paddedSize)
	if err != nil {
		return Matrix{}, err
	}

	bPad, err := Zero(paddedSize, paddedSize)
	if err != nil {
		return Matrix{}, err
	}
	outPad, err := Zero(paddedSize, paddedSize)
	if err != nil {
		return Matrix{}, err
	}

	CopySubMatrix(a, aPad, m, k)
	CopySubMatrix(b, bPad, k, n)

	strassenMultiply(aPad.asView(), bPad.asView(), outPad.asView())

	out = Matrix{
		rows: a.rows,
		cols: b.cols,
		data: make([]int, a.rows*b.cols),
	}

	ExtractMatrix(out, outPad, m, k)

	return out, nil
}

func strassenMultiply(viewA, viewB, viewC matrixView) {
	if viewA.size <= threshold {
		multiplyLeaf(viewA, viewB, viewC)
		return
	}

	half := viewA.size / 2
	atl, atr, abl, abr := viewA.splitQuadrants()
	btl, btr, bbl, bbr := viewB.splitQuadrants()
	ctl, ctr, cbl, cbr := viewC.splitQuadrants()

	p1 := newMatrixView(half)
	p2 := newMatrixView(half)
	p3 := newMatrixView(half)
	p4 := newMatrixView(half)
	p5 := newMatrixView(half)
	p6 := newMatrixView(half)
	p7 := newMatrixView(half)
	tempA := newMatrixView(half)
	tempB := newMatrixView(half)

	// p1 = atl * (btr - bbr)
	tempB.subViews(btr, bbr)
	strassenMultiply(atl, tempB, p1)

	// p2 = (atl + atr) * bbr
	tempA.addViews(atl, atr)
	strassenMultiply(tempA, bbr, p2)

	// p3 = (abl + abr) * btl
	tempA.addViews(abl, abr)
	strassenMultiply(tempA, btl, p3)

	// p4 = abr * (bbl - btl)
	tempB.subViews(bbl, btl)
	strassenMultiply(abr, tempB, p4)

	// p5 = (atl + abr) * (btl + bbr)
	tempA.addViews(atl, abr)
	tempB.addViews(btl, bbr)
	strassenMultiply(tempA, tempB, p5)

	// p6 = (atr - abr) * (bbl + bbr)
	tempA.subViews(atr, abr)
	tempB.addViews(bbl, bbr)
	strassenMultiply(tempA, tempB, p6)

	// p7 = (atl - abl) * (btl + btr)
	tempA.subViews(atl, abl)
	tempB.addViews(btl, btr)
	strassenMultiply(tempA, tempB, p7)

	// ctl = p5 + p4 - p2 + p6
	tempA.addViews(p5, p4)
	tempB.subViews(p6, p2)
	ctl.addViews(tempA, tempB)

	// ctr = p1 + p2
	ctr.addViews(p1, p2)

	// cbl = p3 + p4
	cbl.addViews(p3, p4)

	// cbr = p1 + p5 - p3 - p7
	tempA.addViews(p1, p5)
	tempB.addViews(p3, p7)
	cbr.subViews(tempA, tempB)
}

func multiplyLeaf(viewA, viewB, viewC matrixView) {
	n := viewA.size

	for r := range n {
		rowC := (viewC.rowOffset+r)*viewC.stride + viewC.colOffset
		clear(viewC.data[rowC : rowC+n])
	}

	for i := range n {
		rowA := (viewA.rowOffset+i)*viewA.stride + viewA.colOffset
		rowC := (viewC.rowOffset+i)*viewC.stride + viewC.colOffset

		for k := range n {
			aVal := viewA.data[rowA+k]
			rowB := (viewB.rowOffset+k)*viewB.stride + viewB.colOffset

			for j := range n {
				viewC.data[rowC+j] += aVal * viewB.data[rowB+j]
			}
		}
	}
}
