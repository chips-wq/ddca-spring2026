package main

import (
    "testing"
    "math/rand"
    "sort"
)

const N = 10_000_000

var sinkA, sinkB int

func makeData(sorted bool) []int {
    r := rand.New(rand.NewSource(42))

    arr := make([]int, N)

    for i := range arr {
        arr[i] = r.Intn(256)
    }
    
    if sorted {
        sort.Ints(arr)
    }

    return arr
}

func BenchmarkRandom(b *testing.B) {
    arr := makeData(false)

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        sinkA, sinkB = process(arr)
    }
}

func BenchmarkSorted(b *testing.B) {
    arr := makeData(true)

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        sinkA, sinkB = process(arr)
    }
}

func BenchmarkBranchlessRandom(b *testing.B) {
    arr := makeData(false)

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        sinkA, sinkB = processBranchless(arr)
    }
}

func BenchmarkBranchlessSorted(b *testing.B) {
    arr := makeData(true)

    b.ResetTimer()

    // 30.36ms/op = on average, calling processBranchless took 30.36ms
    for i := 0; i < b.N; i++ {
        sinkA, sinkB = processBranchless(arr) // <-- this is what Go calls an "op"
    }
}
