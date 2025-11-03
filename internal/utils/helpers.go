package utils

import (
	"regexp"
	"strings"
	"unicode"
)

func StringPtr(s string) *string {
	return &s
}

func GenerateSlug(text string) string {
	slug := strings.ToLower(text)
	
	slug = strings.ReplaceAll(slug, " ", "-")
	
	reg := regexp.MustCompile("[^a-z0-9-]+")
	slug = reg.ReplaceAllString(slug, "")
	
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")
	
	slug = strings.Trim(slug, "-")
	
	if slug == "" {
		slug = "produk"
	}
	
	return slug
}

func IsValidSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 255 {
		return false
	}
	
	for _, r := range slug {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' {
			return false
		}
	}
	
	return true
}