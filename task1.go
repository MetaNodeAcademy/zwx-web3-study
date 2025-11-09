package main

import "sort"

// 回文数
// 还可以将数字转为字符串 来实现，但是要多利用空间.
func isPalindrome(x int) bool {
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	revertedNumber := 0
	for x > revertedNumber {
		revertedNumber = revertedNumber*10 + x%10
		x /= 10
	}

	return revertedNumber == x || x == revertedNumber/10
}

// 方法一：哈希表（不符合空间要求）
// 方法二：数学求和（不符合空间要求）
// 方法三：位运算（XOR）
// 利用异或（XOR）运算的性质：
// 任何数和 0 异或，结果仍然是原来的数：a ^ 0 = a
// 任何数和其自身异或，结果是 0：a ^ a = 0
// 异或运算满足交换律和结合律：a ^ b ^ a = (a ^ a) ^ b = 0 ^ b = b
// 前提只出现两次
func singleNumber(nums []int) int {
	result := 0
	for _, num := range nums {
		result ^= num
	}
	return result
}

// stack为啥不用byte数组而用rune，有可能会有中文字符，rune是可以存多个字节的，方便获取比较。
func isValid(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, char := range s {
		switch char {
		case '(', '{', '[':
			stack = append(stack, char)
		case ')', '}', ']':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[char] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) == 0
}

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	for i := 0; i < len(strs[0]); i++ {
		currentChar := strs[0][i]
		for j := 1; j < len(strs); j++ {

			if i == len(strs[j]) || strs[j][i] != currentChar {
				return strs[0][:i]
			}
		}
	}

	return strs[0]
}

func plusOne(digits []int) []int {
	n := len(digits)

	// 从最后一位开始处理
	for i := n - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0 // 当前位变为0，进位
	}

	// 如果所有位都进位了（如 999 -> 1000）
	result := make([]int, n+1)
	result[0] = 1
	return result
}

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}

	return slow + 1
}

func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	result := [][]int{}
	current := intervals[0]

	for i := 1; i < len(intervals); i++ {
		if current[1] >= intervals[i][0] {
			if intervals[i][1] > current[1] {
				current[1] = intervals[i][1]
			}
		} else {
			result = append(result, current)
			current = intervals[i]
		}

	}

	result = append(result, current)
	return result
}
