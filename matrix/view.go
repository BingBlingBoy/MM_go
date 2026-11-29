package matrix

type matrixView struct {
	data      []int
	rowOffset int
	colOffset int
	size      int
	stride    int
}

func newMatrixView(size int) matrixView {
	return matrixView{
		data:   make([]int, size*size),
		size:   size,
		stride: size,
	}
}

func (m Matrix) asView() matrixView {
	return matrixView{
		data:      m.data,
		rowOffset: 0,
		colOffset: 0,
		size:      m.rows,
		stride:    m.cols,
	}
}
func (m matrixView) at(r, c int) int {
	return m.data[(m.rowOffset+r)*m.stride+(m.colOffset+c)]
}

func (m matrixView) set(r, c, val int) {
	m.data[(m.rowOffset+r)*m.stride+(m.colOffset+c)] = val
}

func (m matrixView) splitView(rowDelta, colDelta, size int) matrixView {
	return matrixView{
		data:      m.data,
		rowOffset: m.rowOffset + rowDelta,
		colOffset: m.colOffset + colDelta,
		size:      size,
		stride:    m.stride,
	}
}

func (m matrixView) splitQuadrants() (tl, tr, bl, br matrixView) {
	half := m.size / 2
	return m.splitView(0, 0, half),
		m.splitView(0, half, half),
		m.splitView(half, 0, half),
		m.splitView(half, half, half)
}

func (m matrixView) addViews(x, y matrixView) {
	for r := range x.size {
		rowX := (x.rowOffset+r)*x.stride + x.colOffset
		rowY := (y.rowOffset+r)*y.stride + y.colOffset
		rowM := (m.rowOffset+r)*m.stride + m.colOffset

		for c := range x.size {
			m.data[rowM+c] = x.data[rowX+c] + y.data[rowY+c]
		}
	}
}

func (m matrixView) subViews(x, y matrixView) {
	for r := range x.size {
		rowX := (x.rowOffset+r)*x.stride + x.colOffset
		rowY := (y.rowOffset+r)*y.stride + y.colOffset
		rowM := (m.rowOffset+r)*m.stride + m.colOffset

		for c := range x.size {
			m.data[rowM+c] = x.data[rowX+c] - y.data[rowY+c]
		}
	}
}
