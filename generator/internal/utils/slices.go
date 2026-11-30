package utils

func ExistsByID[E any](items []E, get func(E) string) map[string]bool {
	result := make(map[string]bool, len(items))
	for _, item := range items {
		result[get(item)] = true
	}
	return result
}

func Filter[E any](
	all []E,
	want []string,
	get func(E) string,
) (out []E) {
	allow := make(map[string]bool, len(want))

	for _, id := range want {
		allow[id] = true
	}

	for _, item := range all {
		if allow[get(item)] {
			out = append(out, item)
		}
	}

	return out
}

func Select[E, T any](s []E, f func(E) T) []T {
	r := make([]T, len(s))
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}
