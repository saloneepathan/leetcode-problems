
package main

import "fmt"

func flipLights(n int, presses int) int {
    m := min(n, 6)

    seen := make(map[int]bool)

    // Enumerate all 16 button parity combinations.
    for mask := 0; mask < 16; mask++ {

        // Count buttons pressed an odd number of times.
        count := 0
        for i := 0; i < 4; i++ {
            if mask&(1<<i) != 0 {
                count++
            }
        }

        // Check whether exactly 'presses' presses
        // can produce this parity combination.
        if count > presses || (presses-count)%2 != 0 {
            continue
        }

        // Initially all bulbs are ON.
        state := 0

        for i := 0; i < m; i++ {
            on := true

            // Button 1: Flip all bulbs.
            if mask&1 != 0 {
                on = !on
            }

            // Button 2: Flip even-numbered bulbs.
            if mask&2 != 0 && (i+1)%2 == 0 {
                on = !on
            }

            // Button 3: Flip odd-numbered bulbs.
            if mask&4 != 0 && (i+1)%2 == 1 {
                on = !on
            }

            // Button 4: Flip bulbs at positions 1, 4, 7...
            if mask&8 != 0 && (i+1)%3 == 1 {
                on = !on
            }

            // Store the resulting bulb configuration.
            if on {
                state |= 1 << i
            }
        }

        seen[state] = true
    }

    return len(seen)
}

func main() {
    fmt.Println(flipLights(1, 1)) // 2
    fmt.Println(flipLights(2, 1)) // 3
    fmt.Println(flipLights(3, 1)) // 4
    fmt.Println(flipLights(3, 2)) // 7
}
