package utils

import (
	"math/rand"
	"strings"
)

var chars = strings.Split(
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ", "",
)

func GerarUrl() string {
	var url strings.Builder
	for range 10 {
		url.WriteString(chars[rand.Intn(len(chars) - 1)])
	}
	return url.String()
}
