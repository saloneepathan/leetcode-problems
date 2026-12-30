
from collections import Counter
from typing import List


class Solution:
    def kthDistinct(self, arr: List[str], k: int) -> str:
        # Step 1: Count frequency of every string
        freq = Counter(arr)

        # Step 2: Traverse in original order
        # Consider only strings appearing exactly once
        for s in arr:
            if freq[s] == 1:
                k -= 1

                # Step 3: Return kth distinct string
                if k == 0:
                    return s

        # Not enough distinct strings
        return ""


if __name__ == "__main__":
    sol = Solution()

    arr = ["d", "b", "c", "b", "c", "a"]
    k = 2

    print(sol.kthDistinct(arr, k))
