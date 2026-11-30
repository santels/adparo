package utils

// FilterByIDs returns items in the requested ID order and skips unknown IDs.
func FilterByIDs[E any](
	all []E,
	want []string,
	get func(E) string,
) []E {
	byID := make(map[string]E, len(all))
	for _, item := range all {
		byID[get(item)] = item
	}

	out := make([]E, 0, len(want))
	for _, id := range want {
		if item, ok := byID[id]; ok {
			out = append(out, item)
		}
	}

	return out
}
