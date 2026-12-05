/*
In a grid of 6 by 6 squares you want to place a skyscraper in each square with only some clues:

The height of the skyscrapers is between 1 and 6
No two skyscrapers in a row or column may have the same number of floors
A clue is the number of skyscrapers that you can see in a row or column from the outside
Higher skyscrapers block the view of lower skyscrapers located behind them

Can you write a program that can solve each 6 by 6 puzzle?

Example:

To understand how the puzzle works, this is an example of a row with 2 clues. Seen from the left there are 6 buildings visible while seen from the right side only 1:

 6	  	  	  	  	  	  	 1

There is only one way in which the skyscrapers can be placed. From left-to-right all six buildings must be visible and no building may hide behind another building:

 6	 1	 2	 3	 4	 5	 6	 1

Example of a 6 by 6 puzzle with the solution:

  	   	   	   	2	2	   	  
  	  	  	  	  	  	  	  
  	  	  	  	  	  	  	  
 3	  	  	  	  	  	  	  
  	  	  	  	  	  	  	 6
 4	  	  	  	  	  	  	 3
 4	  	  	  	  	  	  	  
  	  	  	  	  	4	  	  

  	  	  	  	 2	 2	  	  
  	 5	 6	 1	 4	 3	 2	  
  	 4	 1	 3	 2	 6	 5	  
 3	 2	 3	 6	 1	 5	 4	  
  	 6	 5	 4	 3	 2	 1	 6
 4	 1	 2	 5	 6	 4	 3	 3
 4	 3	 4	 2	 5	 1	 6	  
  	  	  	  	  	4	  	  

Task:

Finish:
function solvePuzzle(clues)
Pass the clues in an array of 24 items. The clues are in the array around the clock. Index:
  	 0	 1	 2	 3	 4	 5	  
 23	  	  	  	  	  	  	 6
 22	  	  	  	  	  	  	 7
 21	  	  	  	  	  	  	 8
 20	  	  	  	  	  	  	 9
 19	  	  	  	  	  	  	 10
 18	  	  	  	  	  	  	 11
  	17	16	15	14	13	12	  
If no clue is available, add value `0`
Each puzzle has only one possible solution
`SolvePuzzle()` returns matrix `int[][]`. The first indexer is for the row, the second indexer for the column. Python returns a 6-tuple of 6-tuples, Ruby a 6-Array of 6-Arrays.
MathematicsGamesArraysMatrixAlgorithms
*/
// Solution
package kata

const N = 6

type perm struct {
	v           [N]int
	left, right int
}

func visible(a [N]int, fromLeft bool) int {
	cnt, mx := 0, 0
	for k := 0; k < N; k++ {
		x := a[k]
		if !fromLeft {
			x = a[N-1-k]
		}
		if x > mx {
			mx = x
			cnt++
		}
	}
	return cnt
}

func genPerms() []perm {
	var res []perm
	var cur [N]int
	used := 0
	var rec func(pos int)
	rec = func(pos int) {
		if pos == N {
			res = append(res, perm{cur, visible(cur, true), visible(cur, false)})
			return
		}
		for h := 1; h <= N; h++ {
			if used&(1<<h) != 0 {
				continue
			}
			used |= 1 << h
			cur[pos] = h
			rec(pos + 1)
			used &^= 1 << h
		}
	}
	rec(0)
	return res
}

func SolvePuzzle(clues []int) [][]int {
	perms := genPerms()
	cand := make([][]perm, N)
	for r := 0; r < N; r++ {
		lc, rc := clues[23-r], clues[6+r]
		for _, p := range perms {
			if (lc == 0 || p.left == lc) && (rc == 0 || p.right == rc) {
				cand[r] = append(cand[r], p)
			}
		}
	}
	var grid [N][N]int
	var colUsed, colMax, colSeen [N]int

	var solve func(r int) bool
	solve = func(r int) bool {
		if r == N {
			for c := 0; c < N; c++ {
				bc := clues[17-c]
				if bc == 0 {
					continue
				}
				cnt, mx := 0, 0
				for k := N - 1; k >= 0; k-- {
					if grid[k][c] > mx {
						mx = grid[k][c]
						cnt++
					}
				}
				if cnt != bc {
					return false
				}
			}
			return true
		}
	next:
		for _, p := range cand[r] {
			for c := 0; c < N; c++ {
				if colUsed[c]&(1<<p.v[c]) != 0 {
					continue next
				}
			}
			var nSeen, nMax [N]int
			for c := 0; c < N; c++ {
				nSeen[c], nMax[c] = colSeen[c], colMax[c]
				if p.v[c] > nMax[c] {
					nMax[c] = p.v[c]
					nSeen[c]++
				}
				if tc := clues[c]; tc != 0 {
					if nSeen[c] > tc || nSeen[c]+(N-1-r) < tc {
						continue next
					}
					if nMax[c] == N && nSeen[c] != tc {
						continue next
					}
				}
			}
			oldSeen, oldMax := colSeen, colMax
			for c := 0; c < N; c++ {
				grid[r][c] = p.v[c]
				colUsed[c] |= 1 << p.v[c]
			}
			colSeen, colMax = nSeen, nMax
			if solve(r + 1) {
				return true
			}
			for c := 0; c < N; c++ {
				colUsed[c] &^= 1 << p.v[c]
			}
			colSeen, colMax = oldSeen, oldMax
		}
		return false
	}
	if !solve(0) {
		return nil
	}
	out := make([][]int, N)
	for r := range out {
		out[r] = append([]int(nil), grid[r][:]...)
	}
	return out
}