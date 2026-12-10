/*
Code and examples taken from:
    1. https://www.youtube.com/watch?v=-HNpim5x-IE&t=716s

*/
package main

import "fmt"

func process(arr []int) (int, int) {
    sum := 0
    sum_under_128 := 0
    for i := 0; i < len(arr); i++ {
        if arr[i] < 128 {
            sum_under_128 += arr[i]
        }
        sum += arr[i]
    }
    return sum, sum_under_128
}

func processBranchless(arr []int) (int, int) {
    sum := 0
    sumUnder128 := 0
    for i := 0; i < len(arr); i++ {
        sumUnder128 += arr[i] & ((arr[i] >> 7) - 1)
        sum += arr[i]
    }
    return sum, sumUnder128
}

func main() {
    nums := []int{3, 4, 5, 127, 129}
    a, b := process(nums)
    fmt.Println("hello world", a, b)
}
