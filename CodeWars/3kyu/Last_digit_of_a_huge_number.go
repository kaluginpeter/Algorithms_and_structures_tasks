/*
For a given list [x1, x2, x3, ..., xn] compute the last (decimal) digit of x1 ^ (x2 ^ (x3 ^ (... ^ xn))).

E. g., with the input [3, 4, 2], your code should return 1 because 3 ^ (4 ^ 2) = 3 ^ 16 = 43046721.

Beware: powers grow incredibly fast. For example, 9 ^ (9 ^ 9) has more than 369 millions of digits. lastDigit has to deal with such numbers efficiently.

Corner cases: we assume that 0 ^ 0 = 1 and that lastDigit of an empty list equals to 1.

This kata generalizes Last digit of a large number; you may find useful to solve it beforehand.

AlgorithmsMathematics
*/
// Solution
package kata

func phi(m int) int {
	switch m {
	case 10:
		return 4
	case 4:
		return 2
	}
	return 1
}

func capped(x, m int) int {
	if x < m {
		return x
	}
	return x%m + m
}

func powCapped(base, exp, m int) int {
	result := 1
	base = capped(base, m)
	for exp > 0 {
		if exp&1 == 1 {
			result = capped(result*base, m)
		}
		base = capped(base*base, m)
		exp >>= 1
	}
	return result
}

func isZero(as []int, i int) bool {
	if i == len(as)-1 {
		return as[i] == 0
	}
	return as[i] == 0 && !isZero(as, i+1)
}

func tower(as []int, i, m int) int {
	if m == 1 {
		if isZero(as, i) {
			return 0
		}
		return 1
	}
	if i == len(as)-1 {
		return capped(as[i], m)
	}
	e := tower(as, i+1, phi(m))
	return powCapped(as[i], e, m)
}

func LastDigit(as []int) int {
	if len(as) == 0 { return 1 }
	return tower(as, 0, 10) % 10
}