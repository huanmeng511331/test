package main

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestSortEmpty(t *testing.T) {
	got := Sort([]int{})
	if len(got) != 0 {
		t.Fatalf("Sort(empty) = %v, want empty slice", got)
	}
}

func TestSortSingleElement(t *testing.T) {
	got := Sort([]int{42})
	if !reflect.DeepEqual(got, []int{42}) {
		t.Fatalf("Sort([42]) = %v, want [42]", got)
	}
}

func TestSortAlreadySorted(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	got := Sort(in)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("Sort(%v) = %v, want [1 2 3 4 5]", in, got)
	}
}

func TestSortReverseSorted(t *testing.T) {
	in := []int{5, 4, 3, 2, 1}
	got := Sort(in)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("Sort(%v) = %v, want [1 2 3 4 5]", in, got)
	}
}

func TestSortDuplicates(t *testing.T) {
	in := []int{3, 1, 3, 2, 1, 3}
	got := Sort(in)
	want := []int{1, 1, 2, 3, 3, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sort(%v) = %v, want %v", in, got, want)
	}
}

func TestSortNegativeNumbers(t *testing.T) {
	in := []int{-3, 7, -1, 0, -3, 5}
	got := Sort(in)
	want := []int{-3, -3, -1, 0, 5, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sort(%v) = %v, want %v", in, got, want)
	}
}

func TestSortDoesNotMutateInput(t *testing.T) {
	in := []int{9, 1, 8, 2}
	backup := append([]int(nil), in...)
	_ = Sort(in)
	if !reflect.DeepEqual(in, backup) {
		t.Fatalf("Sort mutated its input: before %v, after %v", backup, in)
	}
}

func TestSortMatchesReferenceSort(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 100; trial++ {
		n := rng.Intn(200)
		in := make([]int, n)
		for i := range in {
			in[i] = rng.Intn(1000) - 500
		}
		got := Sort(in)
		want := make([]int, len(in))
		copy(want, in)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("trial %d mismatch: len=%d got=%v want=%v", trial, n, got, want)
		}
	}
}

func TestSortLargeRandomInput(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	in := make([]int, 10000)
	for i := range in {
		in[i] = rng.Intn(1 << 30)
	}
	got := Sort(in)
	if !IsSorted(got) {
		t.Fatal("large random input failed IsSorted check")
	}
	want := append([]int(nil), in...)
	sort.Ints(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("large random input differs from sort.Ints reference result")
	}
}

func TestIsSorted(t *testing.T) {
	cases := []struct {
		in   []int
		want bool
	}{
		{[]int{}, true},
		{[]int{1}, true},
		{[]int{1, 2, 2, 3}, true},
		{[]int{2, 1}, false},
		{[]int{1, 3, 2}, false},
	}
	for _, c := range cases {
		if got := IsSorted(c.in); got != c.want {
			t.Fatalf("IsSorted(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
