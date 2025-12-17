package random

import (
	"math/rand"
	"sync"
)

var (
	mu  sync.Mutex
	rnd = rand.New(rand.NewSource(rand.Int63()))
)

func NewRandomString(size int) string {
	mu.Lock()
	defer mu.Unlock()

	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	b := make([]rune, size)
	for i := range b {
		b[i] = chars[rnd.Intn(len(chars))]
	}
	return string(b)
}
