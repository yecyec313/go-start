package main

func twoSumMap(nums []int, target int) []int {
	keys := map[int]int{}

	for i, item := range nums {
		complement := target - item
		if _, ok := keys[complement]; ok {
			return []int{keys[complement], i}
		}
		keys[item] = i
	}
	return []int{0, 0}
}

// func twoSumMap(nums []int, target int) []int {
// 	seen := make(map[int]int, len(nums))

// 	for i, num := range nums {
// 		if j, ok := seen[target-num]; ok {
// 			return []int{j, i}
// 		}
// 		seen[num] = i
// 	}
// 	return nil
// }
