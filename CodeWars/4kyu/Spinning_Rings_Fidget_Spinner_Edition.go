/*
This is the performance version of this kata.

Imagine two rings with numbers on them. The inner ring spins clockwise and the outer ring spins anti-clockwise. We start with both rings aligned on 0 at the top, and on each move we spin each ring by 1. How many moves will it take before both rings show the same number at the top again?

The inner ring has integers from 0 to innerMax and the outer ring has integers from 0 to outerMax, where innerMax and outerMax are integers >= 1.

e.g. if innerMax is 2 and outerMax is 3 then after
1 move: inner = 2, outer = 1
2 moves: inner = 1, outer = 2
3 moves: inner = 0, outer = 3
4 moves: inner = 2, outer = 0
5 moves: inner = 1, outer = 1
Therefore it takes 5 moves for the two rings to reach the same number
Therefore spinningRings(2, 3) = 5
e.g. if innerMax is 3 and outerMax is 2 then after
1 move: inner = 3, outer = 1
2 moves: inner = 2, outer = 2
Therefore it takes 2 moves for the two rings to reach the same number
spinningRings(3, 2) = 2
Test input range:

100 tests with 1 <= innerMax, outerMax <= 10000
400 tests with 1 <= innerMax, outerMax <= 2^48
Performance
*/
// Solution
package kata

func halves(c, m uint64) []uint64 {
	var res []uint64
	if c%2 == 0 {
		res = append(res, c/2)
	}
	if (c+m)%2 == 0 {
		res = append(res, (c+m)/2)
	}
	return res
}

func SpinningRings(innerMax, outerMax uint64) uint64 {
	a, b := innerMax+1, outerMax+1

	if a > b {
		for k := uint64(1); ; k++ {
			t := a * k
			if rs := halves(t%b, b); len(rs) > 0 {
				return t - rs[len(rs)-1]
			}
		}
	}

	for j := uint64(0); ; j++ {
		s := b * j
		c := (a - s%a) % a
		for _, r := range halves(c, a) {
			if s+r > 0 {
				return s + r
			}
		}
	}
}