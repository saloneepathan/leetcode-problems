
class Solution:
    def minimumAverageDifference(self, nums: list[int]) -> int:
        n = len(nums)

        right_sum = sum(nums)
        left_sum = 0

        min_diff = float('inf')
        best_index = 0

        for i in range(n):
            # Add current element to left subarray
            left_sum += nums[i]

            # Remove current element from right subarray
            right_sum -= nums[i]

            # Calculate left average
            left_avg = left_sum // (i + 1)

            # Calculate right average
            if i == n - 1:
                right_avg = 0
            else:
                right_avg = right_sum // (n - i - 1)

            # Calculate absolute difference
            diff = abs(left_avg - right_avg)

            # Update minimum difference
            if diff < min_diff:
                min_diff = diff
                best_index = i

        return best_index


# Driver code
if __name__ == "__main__":
    nums = [2, 5, 3, 9, 5, 3]

    sol = Solution()
    result = sol.minimumAverageDifference(nums)

    print("Minimum Average Difference Index:", result)
