package utils

import "strconv"

func GetElementOrDefault[T any](slice []T, index int, defaultValue T) T {
	if index < 0 || index >= len(slice) {
		return defaultValue
	}
	return slice[index]
}

func GetOSArgAsNum(osArgs []string, index int, defaultValue int) int {
	readVal, err := strconv.Atoi(GetElementOrDefault(osArgs, index, strconv.Itoa(defaultValue)))
	if err != nil {
		return defaultValue
	}
	return readVal
}
