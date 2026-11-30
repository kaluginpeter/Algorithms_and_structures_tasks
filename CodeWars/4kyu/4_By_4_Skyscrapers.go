/*
In a grid of 4 by 4 squares you want to place a skyscraper in each square with only some clues:

The height of the skyscrapers is between 1 and 4
No two skyscrapers in a row or column may have the same number of floors
A clue is the number of skyscrapers that you can see in a row or column from the outside
Higher skyscrapers block the view of lower skyscrapers located behind them

Can you write a program that can solve this puzzle?

Example:

To understand how the puzzle works, this is an example of a row with 2 clues. Seen from the left side there are 4 buildings visible while seen from the right side only 1:

 4	    	    	    	    	 1

There is only one way in which the skyscrapers can be placed. From left-to-right all four buildings must be visible and no building may hide behind another building:

 4	 1	 2	 3	 4	 1

Example of a 4 by 4 puzzle with the solution:

  	    	    	 1	 2	  
  	  	  	  	  	  
  	  	  	  	  	 2
 1	  	  	  	  	  
  	  	  	  	  	  
  	  	  	 3	  	  

  	  	  	 1	 2	  
  	 2	 1	 4	 3	  
  	 3	 4	 1	 2	 2
 1	 4	 2	 3	 1	  
  	 1	 3	 2	 4	  
  	  	  	 3	  	  

Task:

Finish:
func SolvePuzzle(clues []int) [][]int
The clues are passed in as an array of 16 items. This array contains the clues around the clock, indexed as follows:
  	 0	 1	   2	   3	  
 15	  	  	  	  	 4
 14	  	  	  	  	 5
 13	  	  	  	  	 6
 12	  	  	  	  	 7
  	11	10	 9	 8	  
If no clue is available, the value `0` is used
Each puzzle has only one possible solution
`SolvePuzzle()` should return a `int[][]` matrix. The first index is the row, the second index is the column. (Python: return a 4-tuple of 4-tuples, Ruby: 4-Array of 4-Arrays)
If you finished this kata you can use your solution as a base for the more challenging kata: 6 By 6 Skyscrapers

Algorithms
*/
// Solution
package kata

const n = 4

func visible(line [n]int) int {
	count, max := 0, 0
	for _, h := range line {
		if h > max {
			max = h
			count++
		}
	}
	return count
}

func permutations() [][n]int {
	var res [][n]int
	var cur [n]int
	used := [n + 1]bool{}
	var rec func(pos int)
	rec = func(pos int) {
		if pos == n {
			res = append(res, cur)
			return
		}
		for h := 1; h <= n; h++ {
			if !used[h] {
				used[h] = true
				cur[pos] = h
				rec(pos + 1)
				used[h] = false
			}
		}
	}
	rec(0)
	return res
}

func reversed(line [n]int) [n]int {
	var r [n]int
	for i := 0; i < n; i++ {
		r[i] = line[n-1-i]
	}
	return r
}

func SolvePuzzle(clues []int) [][]int {
	perms := permutations()
	rowOptions := make([][][n]int, n)
	for r := 0; r < n; r++ {
		left, right := clues[15-r], clues[4+r]
		for _, p := range perms {
			if left != 0 && visible(p) != left {
				continue
			}
			if right != 0 && visible(reversed(p)) != right {
				continue
			}
			rowOptions[r] = append(rowOptions[r], p)
		}
	}

	var grid [n][n]int
	var solve func(r int) bool
	solve = func(r int) bool {
		if r == n {
			for c := 0; c < n; c++ {
				var col [n]int
				for i := 0; i < n; i++ {
					col[i] = grid[i][c]
				}
				if clues[c] != 0 && visible(col) != clues[c] {
					return false
				}
				if clues[11-c] != 0 && visible(reversed(col)) != clues[11-c] {
					return false
				}
			}
			return true
		}
		for _, p := range rowOptions[r] {
			ok := true
			for c := 0; c < n && ok; c++ {
				for i := 0; i < r; i++ {
					if grid[i][c] == p[c] {
						ok = false
						break
					}
				}
			}
			if !ok {
				continue
			}
			grid[r] = p
			if solve(r + 1) {
				return true
			}
		}
		return false
	}

	if !solve(0) {
		return nil
	}
	res := make([][]int, n)
	for i := range res {
		res[i] = append([]int(nil), grid[i][:]...)
	}
	return res
}