/*
Create two functions to encode and then decode a string using the Rail Fence Cipher. This cipher is used to encode a string by placing each character successively in a diagonal along a set of "rails". First start off moving diagonally and down. When you reach the bottom, reverse direction and move diagonally and up until you reach the top rail. Continue until you reach the end of the string. Each "rail" is then read left to right to derive the encoded string.

For example, the string "WEAREDISCOVEREDFLEEATONCE" could be represented in a three rail system as follows:

W       E       C       R       L       T       E
  E   R   D   S   O   E   E   F   E   A   O   C  
    A       I       V       D       E       N    
The encoded string would be:

WECRLTEERDSOEEFEAOCAIVDEN
Write a function/method that takes 2 arguments, a string and the number of rails, and returns the ENCODED string.

Write a second function/method that takes 2 arguments, an encoded string and the number of rails, and returns the DECODED string.

For both encoding and decoding, assume number of rails >= 2 and that passing an empty string will return an empty string.

Note that the example above excludes the punctuation and spaces just for simplicity. There are, however, tests that include punctuation. Don't filter out punctuation as they are a part of the string.

AlgorithmsCiphersCryptographyStringsSecurity
*/
// Solution
package kata

func order(length, n int) []int {
	rails := make([][]int, n)
	rail, step := 0, 1
	for i := 0; i < length; i++ {
		rails[rail] = append(rails[rail], i)
		if n > 1 {
			if rail == 0 {
				step = 1
			} else if rail == n-1 {
				step = -1
			}
			rail += step
		}
	}
	res := make([]int, 0, length)
	for _, r := range rails {
		res = append(res, r...)
	}
	return res
}

func Encode(s string, n int) string {
	runes := []rune(s)
	out := make([]rune, len(runes))
	for k, i := range order(len(runes), n) {
		out[k] = runes[i]
	}
	return string(out)
}

func Decode(s string, n int) string {
	runes := []rune(s)
	out := make([]rune, len(runes))
	for k, i := range order(len(runes), n) {
		out[i] = runes[k]
	}
	return string(out)
}