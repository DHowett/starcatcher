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
