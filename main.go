package main

import "fmt"

func main() {
	sortedSlice := quickSort([]int{5, 6, 3, 8, 9, 1, 25})
	fmt.Print(sortedSlice)
}

func quickSort(slice []int) []int {
	if len(slice)	< 2 { return slice }

	pivot := slice[len(slice)/2]

	var left, right, equal [] int

	for _, number := range slice {
		if number < pivot {
			left = append(left, number)
		} else if number > pivot {
			right = append(right, number)
		} else {
			equal = append(equal, number)
		}
	}

	left = quickSort(left)
	right = quickSort(right)

	var sortedSlice []int
	sortedSlice = append(sortedSlice, left...)
	sortedSlice = append(sortedSlice, equal...)
	sortedSlice = append(sortedSlice, right...)

	return sortedSlice
}

