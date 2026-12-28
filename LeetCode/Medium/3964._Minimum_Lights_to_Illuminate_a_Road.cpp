/*
You are given an integer array lights of length n, representing positions 0 through n - 1 on a road.

For each position i:

If lights[i] = v, where v > 0, there is a working bulb at position i that illuminates every position from max(0, i - v) to min(n - 1, i + v), inclusive.
If lights[i] = 0, there is no working bulb at position i.
A position is visible if it is illuminated by at least one working bulb.

You may install additional bulbs at any positions. Each additional bulb installed at position j illuminates positions from max(0, j - 1) to min(n - 1, j + 1), inclusive.

Return the minimum number of additional bulbs required to make every position on the road visible.

 

Example 1:

Input: lights = [0,0,0,0]

Output: 2

Explanation:

One optimal placement is:

Install an additional bulb at position 1, illuminating positions [0, 1, 2].
Install an additional bulb at position 3, illuminating positions [2, 3].
Therefore, the minimum number of additional bulbs required is 2.

Example 2:

Input: lights = [0,0,0,2,0]

Output: 1

Explanation:

Since lights[3] = 2, the working bulb at position 3 illuminates positions [1, 2, 3, 4].
Installing an additional bulb at position 1 illuminates positions [0, 1, 2], making every position visible.
Therefore, the minimum number of additional bulbs required is 1.
 

Constraints:

1 <= n == lights.length <= 105
0 <= lights[i] <= n
*/
// Solution
// C++ O(N) O(N) SweepLine
class Solution {
public:
    int minLights(vector<int>& lights) {
        size_t n = lights.size();
        std::vector<int> sweepline(n, 0);
        for (size_t i = 0; i < n; ++i) {
            if (lights[i]) ++sweepline[i - std::min(i, (size_t)lights[i])];
            if (lights[i] && i + lights[i] + 1 < n) --sweepline[i + lights[i] + 1];
        }
        int output = 0, offs = 0, cnt = 0;
        for (size_t i = 0; i < n; ++i) {
            cnt += sweepline[i];
            if (!cnt) ++offs;
            if (cnt && offs) {
                output += (offs + 2) / 3; offs = 0;
            }
        }
        if (offs) output += (offs + 2) / 3;
        return output;
    }
};
// Go O(N) O(N) SweepLine
func minLights(lights []int) int {
    var n int = len(lights)
    var sweepline []int = make([]int, n)
    for i, l := range lights {
        if l > 0 { sweepline[i - min(i, l)]++ }
        if l > 0 && i + l + 1 < n { sweepline[i + l + 1]-- }
    }
    var output, offs, cnt int = 0, 0, 0
    for i := 0; i < n; i++ {
        cnt += sweepline[i];
        if cnt == 0 { offs++ }
        if cnt > 0 && offs > 0 {
            output += (offs + 2) / 3
            offs = 0
        }
    }
    if offs > 0 { output += (offs + 2) / 3 }
    return output;
}