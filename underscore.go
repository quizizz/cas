package cas

import (
	"sort"
	"strconv"
)

type keyedGroup[T any] struct {
	key   string
	items []T
}

func groupByKey[T any](items []T, keyOf func(T) string) []keyedGroup[T] {
	index := map[string]int{}
	var groups []keyedGroup[T]
	for _, item := range items {
		key := keyOf(item)
		position, found := index[key]
		if !found {
			position = len(groups)
			index[key] = position
			groups = append(groups, keyedGroup[T]{key: key})
		}
		groups[position].items = append(groups[position].items, item)
	}
	return jsPropertyOrder(groups)
}

func jsPropertyOrder[T any](groups []keyedGroup[T]) []keyedGroup[T] {
	var indexed []keyedGroup[T]
	var named []keyedGroup[T]
	for _, group := range groups {
		if jsIsArrayIndex(group.key) {
			indexed = append(indexed, group)
		} else {
			named = append(named, group)
		}
	}
	if len(indexed) == 0 {
		return groups
	}
	sort.SliceStable(indexed, func(i, j int) bool {
		a, _ := strconv.ParseUint(indexed[i].key, 10, 64)
		b, _ := strconv.ParseUint(indexed[j].key, 10, 64)
		return a < b
	})
	return append(indexed, named...)
}

func uniqueStrings(items []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

func sortJSStrings(items []string) []string {
	sort.SliceStable(items, func(i, j int) bool {
		return jsStringLess(items[i], items[j])
	})
	return items
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func differenceStrings(a, b []string) []string {
	result := []string{}
	for _, item := range a {
		if !containsString(b, item) {
			result = append(result, item)
		}
	}
	return result
}
