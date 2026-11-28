package config

import (
	"regexp"
	"strings"
)

// This file holds the two location identifiers the Chinese weather sources use:
// Amap's six-digit administrative code (adcode) and sojson's nine-digit
// 101-prefixed city code. Both are opaque numbers users rarely know, so the
// helpers here do two things:
//
//   - Normalize* accepts what people actually paste (surrounding spaces, quotes,
//     or a whole URL whose path carries the code) and extracts the code;
//   - Is* lets validation reject an obviously wrong value before a request is
//     spent on it.
//
// A bare digits string is never rewritten: a mistyped "4501" must surface as a
// validation error instead of silently becoming the first six digits of
// something else.

// amapProvincePrefixes are the two-digit prefixes of the GB/T 2260 codes: the
// province-level divisions Amap can answer for. Checking the prefix catches the
// common paste mistakes (postal code, phone number, sojson city code) locally.
var amapProvincePrefixes = map[string]struct{}{
	"11": {}, "12": {}, "13": {}, "14": {}, "15": {}, // North China
	"21": {}, "22": {}, "23": {}, // Northeast
	"31": {}, "32": {}, "33": {}, "34": {}, "35": {}, "36": {}, "37": {}, // East
	"41": {}, "42": {}, "43": {}, "44": {}, "45": {}, "46": {}, // Central-South
	"50": {}, "51": {}, "52": {}, "53": {}, "54": {}, // Southwest
	"61": {}, "62": {}, "63": {}, "64": {}, "65": {}, // Northwest
	"71": {}, "81": {}, "82": {}, // Taiwan, Hong Kong, Macau
}

// cityCodePattern matches sojson's / China Weather's nine-digit city code. It is
// deliberately unanchored: users paste the city page URL, and the code is only
// one part of it.
var cityCodePattern = regexp.MustCompile(`101\d{6}`)

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// IsAdcode reports whether s is a plausible six-digit administrative code.
func IsAdcode(s string) bool {
	if len(s) != 6 || !allDigits(s) {
		return false
	}
	_, ok := amapProvincePrefixes[s[:2]]
	return ok
}

// IsCityCode reports whether s is a nine-digit 101-prefixed city code.
func IsCityCode(s string) bool {
	return len(s) == 9 && strings.HasPrefix(s, "101") && allDigits(s)
}

// IsPlaceName reports whether s should be handed to the provider's geocoder
// instead of being used as a code. Names are everything that is not a bare
// digits string: "南宁", "南宁市青秀区", or "Nanning". A bare digits string is
// never a name, so "999999" stays a (bad) code and the provider's own error
// surfaces, which is easier to explain than a failed geocode lookup.
func IsPlaceName(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && !IsAdcode(s) && !allDigits(s)
}

// NormalizeAdcode extracts a six-digit code from pasted text. A bare digits
// string is returned unchanged (right or wrong, Validate decides); text without
// an embedded code is kept as a place name for the adapter to resolve.
func NormalizeAdcode(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || allDigits(s) {
		return s
	}
	if code := firstAdcodeIn(s); code != "" {
		return code
	}
	return s
}

// NormalizeCityCode extracts a 101-prefixed code from pasted text, e.g.
// "https://www.weather.com.cn/weather/101010100.shtml" -> "101010100".
func NormalizeCityCode(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || allDigits(s) {
		return s
	}
	if code := cityCodePattern.FindString(s); code != "" {
		return code
	}
	return s
}

// firstAdcodeIn returns the first six-byte window of s that looks like an
// administrative code. Non-ASCII bytes can never satisfy IsAdcode, so scanning
// byte windows cannot split a multi-byte character into a false match.
func firstAdcodeIn(s string) string {
	for i := 0; i+6 <= len(s); i++ {
		if candidate := s[i : i+6]; IsAdcode(candidate) {
			return candidate
		}
	}
	return ""
}
