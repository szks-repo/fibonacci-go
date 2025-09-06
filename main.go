package main

import (
	"fmt"
	"math/big"
)

type FibonacciIter struct {
	prev *big.Int
	curr *big.Int
}

func NewFibonacciIterator() *FibonacciIter {
	return &FibonacciIter{
		prev: big.NewInt(1),
		curr: big.NewInt(1),
	}
}

func (f *FibonacciIter) Next() *big.Int {
	result := new(big.Int).Set(f.prev)

	next := new(big.Int).Add(f.prev, f.curr)

	f.prev.Set(f.curr)
	f.curr.Set(next)

	return result
}

func (f *FibonacciIter) Peek() *big.Int {
	return new(big.Int).Set(f.prev)
}

func (f *FibonacciIter) Reset() {
	f.prev.SetInt64(0)
	f.curr.SetInt64(1)
}

func main() {
	fib := NewFibonacciIterator()
	for i := 0; i < 100; i++ {
		fmt.Printf("F(%d) = %s\n", i, fib.Next().String())
	}
}
