/*
You are given an integer array nums.

A subarray is arithmetic if the difference between consecutive elements in the subarray is constant.

You can replace at most one element in nums with any integer. Then, you select an arithmetic subarray from nums.

Return an integer denoting the maximum length of the arithmetic subarray you can select.

 

Example 1:

Input: nums = [9,7,5,10,1]

Output: 5

Explanation:

Replace nums[3] = 10 with 3. The array becomes [9, 7, 5, 3, 1].
Select the subarray [9, 7, 5, 3, 1], which is arithmetic because consecutive elements have a common difference of -2.
Example 2:

Input: nums = [1,2,6,7]

Output: 3

Explanation:

Replace nums[0] = 1 with -2. The array becomes [-2, 2, 6, 7].
Select the subarray [-2, 2, 6, 7], which is arithmetic because consecutive elements have a common difference of 4.
 

Constraints:

4 <= nums.length <= 105
1 <= nums[i] <= 105
 

*/
// Solution
// C++ O(N) O(N) Prefix Suffix DynamicProgramming
class Solution {
public:
    int longestArithmetic(vector<int>& nums) {
        int n = nums.size();
        std::vector<int> nextLength(n, 0);
        nextLength[n - 1] = 1;
        nextLength[n - 2] = 2;
        for (int i = n - 3; i >= 0; --i) {
            if (nums[i + 1] - nums[i] == nums[i + 2] - nums[i + 1]) {
                nextLength[i] += nextLength[i + 1];
            } else ++nextLength[i];
            ++nextLength[i];
        }
        std::vector<int> prevLength(n, 0);
        prevLength[0] = 1;
        prevLength[1] = 2;
        for (int i = 2; i < n; ++i) {
            if (nums[i] - nums[i - 1] == nums[i - 1] - nums[i - 2]) {
                prevLength[i] += prevLength[i - 1];
            } else ++prevLength[i];
            ++prevLength[i];
        }
        
        int output = 0;
        for (int i = 0; i < n; ++i) {
            output = std::max(output, nextLength[i]);
            output = std::max(output, prevLength[i]);
            if (i) output = std::max(output, nextLength[i] + 1);
            if (i + 1 < n) output = std::max(output, prevLength[i] + 1);
            
            if (i >= 2 && i + 1 < n && nums[i + 1] - nums[i - 1] == ((nums[i - 1] - nums[i - 2]) << 1)) {
                output = std::max(output, prevLength[i - 1] + 1 + (i + 2 < n && nums[i + 2] - nums[i + 1] == nums[i - 1] - nums[i - 2] ? nextLength[i + 1] : 1));
            }
            if (i >= 1 && i + 2 < n && nums[i + 1] - nums[i - 1] == ((nums[i + 2] - nums[i + 1]) << 1)) {
                output = std::max(output, (i >= 2 && nums[i - 1] - nums[i - 2] == nums[i + 2] - nums[i + 1] ? prevLength[i - 1] : 1) + 1 + nextLength[i + 1]);
            }
        }
        return output;
    }
};