# You are given a 0-indexed string s that has lowercase English letters in its even indices and digits in its odd indices.
#
# There is a function shift(c, x), where c is a character and x is a digit, that returns the xth character after c.
#
# For example, shift('a', 5) = 'f' and shift('x', 0) = 'x'.
# For every odd index i, you want to replace the digit s[i] with shift(s[i-1], s[i]).
#
# Return s after replacing all digits. It is guaranteed that shift(s[i-1], s[i]) will never exceed 'z'.
#
#
#
# Example 1:
#
# Input: s = "a1c1e1"
# Output: "abcdef"
# Explanation: The digits are replaced as follows:
# - s[1] -> shift('a',1) = 'b'
# - s[3] -> shift('c',1) = 'd'
# - s[5] -> shift('e',1) = 'f'
# Example 2:
#
# Input: s = "a1b2c3d4e"
# Output: "abbdcfdhe"
# Explanation: The digits are replaced as follows:
# - s[1] -> shift('a',1) = 'b'
# - s[3] -> shift('b',2) = 'd'
# - s[5] -> shift('c',3) = 'f'
# - s[7] -> shift('d',4) = 'h'
#
#
# Constraints:
#
# 1 <= s.length <= 100
# s consists only of lowercase English letters and digits.
# shift(s[i-1], s[i]) <= 'z' for all odd indices i.
# Solution 1 - Using builtin function
# Complexity
# Time complexity: O(N)
# Space complexity: O(N)
# Code
class Solution:
    def replaceDigits(self, s: str) -> str:
        letters: list[str] = list(s)
        for i in range(len(letters)):
            if i % 2 != 0:
                letters[i] = chr(ord(letters[i - 1]) + int(letters[i]))
        return ''.join(letters)
# Solution 2 - Implementing shift function
# Complexity
# Time complexity: O(N)
# Space complexity: O(N)
# Code
from string import ascii_lowercase
class Solution:
    def shift(self, char, step):
        return ascii_lowercase[ascii_lowercase.index(char) + step]
    def replaceDigits(self, s: str) -> str:
        letters: list[str] = list(s)
        for i in range(len(letters)):
            if i % 2 != 0:
                letters[i] = self.shift(letters[i - 1], int(letters[i]))
        return ''.join(letters)


# C++ O(N) O(1) String
class Solution {
public:
    string replaceDigits(string s) {
        for (size_t i = 1; i < s.size(); i += 2) {
            s[i] = s[i - 1] + (s[i] - '0');
        }
        return s;
    }
};
# Go O(N) O(N) String
func replaceDigits(s string) string {
    var output []byte = []byte{}
    var tmp rune
    for i, ch := range s {
        if i & 1 == 1 {
            output = append(output, byte(tmp + (ch - '0')))
        } else { output = append(output, s[i]) }
        tmp = ch
    }
    return string(output)
}