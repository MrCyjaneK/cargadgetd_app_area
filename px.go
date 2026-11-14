package main

func px(n int, sc float32) int {
	v := int(float32(n)*sc + 0.5)
	if v < 1 {
		return 1
	}
	return v
}
