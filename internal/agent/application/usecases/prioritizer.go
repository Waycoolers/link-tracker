package usecases

import "strings"

const (
	LowPriority    = "LOW"
	MediumPriority = "MEDIUM"
	HighPriority   = "HIGH"
)

var priorityWeights = map[string]int{
	LowPriority:    1,
	MediumPriority: 2,
	HighPriority:   3,
}

func GetPriority(text string, highKeywords []string, lowKeywords []string) string {
	text = strings.ToLower(text)

	replacer := strings.NewReplacer(".", " ", ",", " ", "!", " ", "?", " ", "\n", " ", ":", " ", ";", " ",
		"(", " ", ")", " ", "[", " ", "]", " ")
	cleanText := replacer.Replace(text)

	words := strings.Fields(cleanText)

	for _, word := range words {
		for _, kw := range highKeywords {
			if word == strings.ToLower(kw) {
				return HighPriority
			}
		}

		for _, kw := range lowKeywords {
			if word == strings.ToLower(kw) {
				return LowPriority
			}
		}
	}

	return MediumPriority
}
