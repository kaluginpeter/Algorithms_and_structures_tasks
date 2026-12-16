/*
You are given an integer array nums.

You are allowed to replace at most one element in the array with any other integer value of your choice.

Return the length of the longest non-decreasing subarray that can be obtained after performing at most one replacement.

An array is said to be non-decreasing if each element is greater than or equal to its previous one (if it exists).

 

Example 1:

Input: nums = [1,2,3,1,2]

Output: 4

Explanation:

Replacing nums[3] = 1 with 3 gives the array [1, 2, 3, 3, 2].

The longest non-decreasing subarray is [1, 2, 3, 3], which has a length of 4.

Example 2:

Input: nums = [2,2,2,2,2]

Output: 5

Explanation:

All elements in nums are equal, so it is already non-decreasing and the entire nums forms a subarray of length 5.

 

Constraints:

1 <= nums.length <= 105
-109 <= nums[i] <= 109​​​​​​​
*/
// Solution
// C++ O(N) O(N) DynamicProgramming
class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n = nums.size();
        std::vector<int> nextSeqLen(n + 1, 0), prevSeqLen(n + 1, 0);
        for (int i = n - 1; i >= 0; --i) {
            if (nums[i] <= nums[(i == n - 1 ? i : i + 1)]) nextSeqLen[i] += nextSeqLen[i + 1];
            ++nextSeqLen[i];
        }
        for (int i = 1; i <= n; ++i) {
            if (nums[i - 1] >= nums[(i == 1 ? i - 1 : i - 2)]) prevSeqLen[i] += prevSeqLen[i - 1];
            ++prevSeqLen[i];
        }
        int output = 0;
        for (int i = 0; i < n; ++i) {
            if (nums[i - (i ? 1 : 0)] > nums[i]) {
                output = std::max(output, prevSeqLen[i] + 1); // Skip current
                output = std::max(output, nextSeqLen[i] + (i ? 1 : 0)); // Skip previous
                if (i > 1 && i + 1 != n && nums[i - 2] <= nums[i]) { // Skip previous with extend
                    output = std::max(output, prevSeqLen[i - 1] + 1 + nextSeqLen[i]);
                }
                if (i > 1 && i + 1 != n && nums[i - 1] <= nums[i + 1]) { // Skip current with extend
                    output = std::max(output, prevSeqLen[i] + 1 + nextSeqLen[i + 1]);
                }
            } else output = std::max(output, (prevSeqLen[i + 1] + nextSeqLen[i]) - 1); // Connect both
        }
        return output;
    }
};
// Let's consider the case, when we meet a "break" of our sequence
// The main idea here is that we need to make as smallest as possible current element
// of the sequence, cause the smallest it is the higher the chance that the next element
// is the greater or equal than the current element
// So, but we need to consider the cases, cause we cannot just decrease some element(we
// need to maintain a valid sequence by the way)
// Let's nums[i - 1] is > nums[i], so we can either:
// 1) Make nums[i] as nums[i - 1](increase current value)
// So when we increase the current element, and to count the length of the valid sequence
// We need to know: the length of the sueqnce that end up on nums[i - 1] plus the length of the sequence that maximum
// 2) Decrease nums[i - 1] such that nums[i - 1] <= nums[i](remain current the same). But for that case,
// since we need to maintain a valid sequence we can only decrease nums[i - 1] up to nums[i - 2](
// if that exist), so that case is possible only and only if nums[i - 2](if exist) <= nums[i].
// Then in that case to measure the current sequence we need to know how much length of correct
// sequence without swaps are exist starting from nums[i:] plus the length of the valid
// sequence ending at nums[i - 1]