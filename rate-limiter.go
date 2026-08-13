package main

import (
	"net/http"
	"time"
)

func rateLimiter(ipStorage *map[string][]int, allowedLimit int, handleFunc, rateLimitHandler func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)
		ok := compareIpAccess(ipStorage, ip, allowedLimit)

		(*ipStorage)[ip] = append((*ipStorage)[ip], int(time.Now().Unix()))

		if !ok {
			rateLimitHandler(w, r)
		}

		handleFunc(w, r)
	}
}

func compareIpAccess(ipStorage *map[string][]int, clientIP string, allowedLimit int) bool {
	val, exists := (*ipStorage)[clientIP]
	if !exists {
		return true
	}

	current := int(time.Now().Unix())

	validIdx := 0
	for _, ts := range val {
		if ts + 60 >= current {
			val[validIdx] = ts
			validIdx++
		}
	}
	val = val[:validIdx]

	(*ipStorage)[clientIP] = val

	if len(val) < allowedLimit {
		return true
	}
	return false
}
