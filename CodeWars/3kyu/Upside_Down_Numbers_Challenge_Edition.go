/*
Welcome to the Challenge Edition of Upside-Down Numbers
In the original kata by @KenKamau you were limited to integers below 2^17. Here, you will be given strings of digits of up to 42 characters in length (upper bound is 10^42 - 1).

Your task is essentially the same, but an additional challenge is creating a fast, efficient solution.

Input:
Your function will receive two strings, each comprised of digits representing a positive integer. These two values will represent the upper and lower bounds of a range.

Output:
Your function must return the number of valid upside down numbers within the range of the two input arguments, including both upper and lower bounds.

What is an Upside-Down Number?
An upside down number is an integer that appears the same when rotated 180 degrees, as illustrated below.

1961 - OK, 88 - OK, 101 - OK, 25 - No

Example:

var x,y string = "0","25"
upsideDown(x,y); //4
//the valid numbers in the range are 0, 1, 8, and 11
Additional Notes:
All inputs will be valid.
The first argument will always be less than the second argument (ie. the range will always be valid).
If you enjoyed this kata, be sure to check out my other katas.

PerformanceAlgorithms
*/
// Solution
package kata

var rot = map[byte]byte{'0': '0', '1': '1', '8': '8', '6': '9', '9': '6'}

func valid(s string) bool {
	L := len(s)
	for i := 0; i < L; i++ {
		r, ok := rot[s[i]]
		if !ok || s[L-1-i] != r {
			return false
		}
	}
	return L == 1 || s[0] != '0'
}

func allowed(L, i int) string {
	h := (L + 1) / 2
	switch {
	case L == 1:
		return "18"
	case i == 0:
		return "1689"
	case L%2 == 1 && i == h-1:
		return "018"
	}
	return "01689"
}

func f(x string) uint64 {
	if x == "0" {
		return 1
	}
	total := uint64(1)
	n := len(x)
	for L := 1; L < n; L++ {
		c := uint64(1)
		for i := 0; i < (L+1)/2; i++ {
			c *= uint64(len(allowed(L, i)))
		}
		total += c
	}
	h := (n + 1) / 2
	suffix := make([]uint64, h+1)
	suffix[h] = 1
	for i := h - 1; i >= 0; i-- {
		suffix[i] = suffix[i+1] * uint64(len(allowed(n, i)))
	}
	for i := 0; i < h; i++ {
		a := allowed(n, i)
		ok := false
		for j := 0; j < len(a); j++ {
			if a[j] < x[i] {
				total += suffix[i+1]
			}
			if a[j] == x[i] {
				ok = true
			}
		}
		if !ok {
			return total
		}
	}
	b := []byte(x)
	for i := 0; i < n/2; i++ {
		b[n-1-i] = rot[b[i]]
	}
	if n%2 == 1 && !(b[n/2] == '0' || b[n/2] == '1' || b[n/2] == '8') {
		return total
	}
	if string(b) <= x {
		total++
	}
	return total
}

func UpsideDown(n1, n2 string) uint64 {
	r := f(n2) - f(n1)
	if valid(n1) {
		r++
	}
	return r
}