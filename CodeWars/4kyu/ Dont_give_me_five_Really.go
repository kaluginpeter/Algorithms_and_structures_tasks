/*
This kata is the performance version of Don't give me five by user5036852.

Your mission, should you accept it, is to return the count of all integers in a given range which do not contain the digit 5 (in base 10 representation).
You are given the start and the end of the integer range. The start and the end are both inclusive.

Examples:

1,9 -> 1,2,3,4,6,7,8,9 -> return 8
4,17 -> 4,6,7,8,9,10,11,12,13,14,16,17 -> return 12
The result may contain fives. ;-)
The start will always be smaller than the end. Both numbers can be also negative.

The regions can be very large and there will be a large number of test cases. So brute force solutions will certainly time out!

Good luck, warrior!

AlgorithmsMathematicsPerformance
*/
// Solution
package kata

import "strconv"

func g(n int) int {
	if n < 0 { return 0 }
	s := strconv.Itoa(n)
	pow9 := make([]int, len(s))
	pow9[0] = 1
	for i := 1; i < len(s); i++ {
		pow9[i] = pow9[i-1] * 9
	}
	res := 0
	for i := 0; i < len(s); i++ {
		d := int(s[i] - '0')
		less := d
		if d > 5 {
			less--
		}
		res += less * pow9[len(s)-1-i]
		if d == 5 {
			return res
		}
	}
	return res + 1
}

func DontGiveMeFive(start, end int) int {
	switch {
	case start >= 0:
		return g(end) - g(start-1)
	case end <= 0:
		return g(-start) - g(-end-1)
	default:
		return (g(-start) - 1) + g(end)
	}
}