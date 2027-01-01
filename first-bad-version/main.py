
def isBadVersion(version: int) -> bool:
    bad = 4  # First bad version
    return version >= bad


class Solution:
    def firstBadVersion(self, n: int) -> int:
        left, right = 1, n

        while left < right:
            mid = left + (right - left) // 2

            if isBadVersion(mid):
                right = mid
            else:
                left = mid + 1

        return left


# Driver code
if __name__ == "__main__":
    n = 5

    solution = Solution()
    result = solution.firstBadVersion(n)

    print("First bad version:", result)
