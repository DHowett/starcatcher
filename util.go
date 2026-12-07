package main

func intoMapFunc[S ~[]V, K comparable, V any](s S, f func(v V) K) map[K]V {
	m := make(map[K]V, len(s))
	for _, v := range s {
		m[f(v)] = v
	}
	return m
}

func intoMapOptionalFunc[S ~[]V, K comparable, V any](s S, f func(v V) K) map[K]V {
	m := make(map[K]V, len(s))
	for _, v := range s {
		k := f(v)
		if k != *new(K) {
			m[f(v)] = v
		}
	}
	return m
}

func intoSetFunc[S ~[]V, K comparable, V any](s S, f func(v V) K) map[K]bool {
	m := make(map[K]bool, len(s))
	for _, v := range s {
		k := f(v)
		if k != *new(K) {
			m[f(v)] = true
		}
	}
	return m
}

// Given a sorted slice s, returns the index before which
// exist all elements which satisfy predicate f.
func lowerBoundFunc[S ~[]V, V any](s S, f func(v V) bool) int {
	// cribbed from an example C++ implementation
	c := len(s)
	first := 0
	for c > 0 {
		st := c / 2
		i := first + st

		if f(s[i]) {
			first = i + 1
			// we have just under half as many elements remaining
			c -= st + 1
		} else {
			// we have exactly the other half of elements remaining
			c = st
		}
	}

	return first
}
