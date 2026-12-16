/*
Given two numbers: 'left' and 'right' (1 <= 'left' <= 'right' <= 200000000000000) return sum of all '1' occurencies in binary representations of numbers between 'left' and 'right' (including both)

Example:
countOnes 4 7 should return 8, because:
4(dec) = 100(bin), which adds 1 to the result.
5(dec) = 101(bin), which adds 2 to the result.
6(dec) = 110(bin), which adds 2 to the result.
7(dec) = 111(bin), which adds 3 to the result.
So finally result equals 8.
WARNING: Segment may contain billion elements, to pass this kata, your solution cannot iterate through all numbers in the segment!

BinaryPerformanceAlgorithms
*/
// Solution
package kata

func f(n uint64) uint64 {
	var res, prefixOnes uint64
	for k := 63; k >= 0; k-- {
		if n >> uint(k) & 1 == 1 {
			if k > 0 {
				res += uint64(k) << uint(k - 1)
			}
			res += prefixOnes << uint(k)
			prefixOnes++
		}
	}
	return res + prefixOnes
}

func CountOnes(left, right uint64) uint64 {
	return f(right) - f(left - 1)
}