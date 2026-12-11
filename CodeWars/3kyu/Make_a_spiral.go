/*
Your task, is to create a NxN spiral with a given size.

For example, spiral with size 5 should look like this:

00000
....0
000.0
0...0
00000
and with the size 10:

0000000000
.........0
00000000.0
0......0.0
0.0000.0.0
0.0..0.0.0
0.0....0.0
0.000000.0
0........0
0000000000
Return value should contain array of arrays, of 0 and 1, with the first row being composed of 1s. For example for given size 5 result should be:

[[1,1,1,1,1],[0,0,0,0,1],[1,1,1,0,1],[1,0,0,0,1],[1,1,1,1,1]]
Because of the edge-cases for tiny spirals, the size will be at least 5.

General rule-of-a-thumb is, that the snake made with '1' cannot touch to itself.

AlgorithmsArraysLogic
*/
// Solution
package kata

func Spiralize(size int) [][]int {
	g := make([][]int, size)
	for i := range g {
		g[i] = make([]int, size)
	}
	dr := [4]int{0, 1, 0, -1}
	dc := [4]int{1, 0, -1, 0}

	canMove := func(r, c, nr, nc int) bool {
		if nr < 0 || nc < 0 || nr >= size || nc >= size || g[nr][nc] == 1 {
			return false
		}
		for k := 0; k < 4; k++ {
			ar, ac := nr+dr[k], nc+dc[k]
			if (ar == r && ac == c) || ar < 0 || ac < 0 || ar >= size || ac >= size {
				continue
			}
			if g[ar][ac] == 1 {
				return false
			}
		}
		return true
	}

	r, c, d, stuck := 0, 0, 0, 0
	g[0][0] = 1
	for stuck < 2 {
		nr, nc := r+dr[d], c+dc[d]
		if canMove(r, c, nr, nc) {
			r, c = nr, nc
			g[r][c] = 1
			stuck = 0
		} else {
			d = (d + 1) % 4
			stuck++
		}
	}
	return g
}