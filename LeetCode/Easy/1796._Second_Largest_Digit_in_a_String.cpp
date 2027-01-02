/*
Given an alphanumeric string s, return the second largest numerical digit that appears in s, or -1 if it does not exist.

An alphanumeric string is a string consisting of lowercase English letters and digits.

 

Example 1:

Input: s = "dfa12321afd"
Output: 2
Explanation: The digits that appear in s are [1, 2, 3]. The second largest digit is 2.
Example 2:

Input: s = "abc1111"
Output: -1
Explanation: The digits that appear in s are [1]. There is no second largest digit. 
 

Constraints:

1 <= s.length <= 500
s consists of only lowercase English letters and digits.
*/
// Solution
// C++ O(N) O(1) String
class Solution {
public:
    int secondHighest(string s) {
        int first = -1, second = -1;
        for (char& ch : s) {
            if (std::isdigit(ch)) {
                int tmp = ch - '0';
                if (tmp > first) {
                    second = first; first = tmp;
                } else if (tmp != first && tmp > second) second = tmp;
            }
        }
        return second;
    }
};
// Go O(N) O(1) String
import "unicode"
func secondHighest(s string) int {
    var first, second int = -1, -1
    for _, ch := range s {
        if unicode.IsDigit(ch) {
            var tmp int = int(ch - '0')
            if tmp > first {
                second = first
                first = tmp
            } else if tmp != first && tmp > second { second = tmp }
        }
    }
    return second
}
// Python O(N) O(1) String
class Solution:
    def secondHighest(self, s: str) -> int:
        first = second = -1
        for ch in s:
            if ch.isdigit():
                tmp: int = int(ch)
                if tmp > first:
                    second, first = first, tmp
                elif tmp != first and tmp > second: second = tmp
        return second