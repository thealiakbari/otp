package otp

import (
	"strconv"
	"time"

	"golang.org/x/exp/rand"
)

func GenOTP(n int) string {
	rand.Seed(uint64(time.Now().UnixNano()))
	min := 1
	for i := 1; i < n; i++ {
		min *= 10
	}
	max := min*10 - 1
	v := rand.Intn(max-min+1) + min
	return strconv.Itoa(v)
}
