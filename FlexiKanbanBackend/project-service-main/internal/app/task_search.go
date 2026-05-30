package app

import (
	"fmt"
	"strings"
	"unicode"

	"project-service-main/internal/domain"
)

func fuzzyMatchQuery(query string, text string) bool {
	if strings.TrimSpace(query) == "" {
		return true
	}
	t := normalizeSearchText(text)
	if t == "" {
		return false
	}
	for _, variant := range phraseVariants(query) {
		if matchTokens(variant, t) {
			return true
		}
	}
	if matchQueryWithTokenVariants(query, t) {
		return true
	}
	return false
}

func phraseVariants(query string) []string {
	variants := make([]string, 0, 2)
	appendVariant := func(value string) {
		normalized := normalizeSearchText(value)
		if normalized == "" {
			return
		}
		for _, existing := range variants {
			if existing == normalized {
				return
			}
		}
		variants = append(variants, normalized)
	}

	appendVariant(query)
	appendVariant(swapKeyboardLayout(query))
	return variants
}

func matchQueryWithTokenVariants(query string, text string) bool {
	queryTokens := splitTokens(query)
	if len(queryTokens) == 0 {
		return true
	}
	textTokens := splitTokens(text)
	if len(textTokens) == 0 {
		return false
	}

	for _, queryToken := range queryTokens {
		variants := tokenVariants(queryToken)
		matched := false
		for _, textToken := range textTokens {
			if tokenMatchesAny(variants, textToken) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func tokenVariants(token string) []string {
	variants := make([]string, 0, 2)
	appendVariant := func(value string) {
		normalized := normalizeSearchText(value)
		if normalized == "" {
			return
		}
		for _, existing := range variants {
			if existing == normalized {
				return
			}
		}
		variants = append(variants, normalized)
	}

	appendVariant(token)
	appendVariant(swapKeyboardLayout(token))
	return variants
}

func tokenMatchesAny(queryVariants []string, textToken string) bool {
	for _, variant := range queryVariants {
		if tokenMatches(variant, textToken) {
			return true
		}
	}
	return false
}

func taskSearchScore(task *domain.Task, query string) int {
	if task == nil || strings.TrimSpace(query) == "" {
		return 0
	}

	score := 0
	score += searchFieldScore(query, task.ID.String(), 260)
	score += searchFieldScore(query, task.Title, 180)
	if task.Description != nil {
		score += searchFieldScore(query, *task.Description, 110)
	}
	if task.Comment != nil {
		score += searchFieldScore(query, *task.Comment, 95)
	}
	if task.Priority != nil {
		score += searchFieldScore(query, *task.Priority, 80)
	}
	if task.Difficulty != nil {
		score += searchFieldScore(query, *task.Difficulty, 70)
	}
	if task.ColorIndication != nil {
		score += searchFieldScore(query, *task.ColorIndication, 45)
	}
	if task.SubProjectID != nil {
		score += searchFieldScore(query, task.SubProjectID.String(), 40)
	}
	score += searchFieldScore(query, strings.Join(task.Assignees, " "), 35)
	score += searchFieldScore(query, strings.Join(task.Reviewers, " "), 35)
	score += searchFieldScore(query, strings.Join(task.Links, " "), 30)
	score += searchFieldScore(query, strings.Join(task.VisibleForRoles, " "), 25)
	score += searchFieldScore(query, strings.Join(task.AssigneesImg, " "), 20)
	score += searchFieldScore(query, collectTaskPathTitles(task.Path), 35)
	score += searchFieldScore(query, strings.Join(flattenSearchValue(task.Sprint), " "), 50)
	score += searchFieldScore(query, strings.Join(flattenSearchValue(task.Status), " "), 45)
	score += searchFieldScore(query, strings.Join(flattenSearchValue(task.Style), " "), 30)
	return score
}

func searchFieldScore(query string, text string, weight int) int {
	if weight <= 0 || strings.TrimSpace(query) == "" || strings.TrimSpace(text) == "" {
		return 0
	}
	normalizedQuery := normalizeSearchText(query)
	normalizedText := normalizeSearchText(text)
	if normalizedQuery == "" || normalizedText == "" {
		return 0
	}
	switch {
	case normalizedText == normalizedQuery:
		return weight + 60
	case strings.HasPrefix(normalizedText, normalizedQuery):
		return weight + 40
	case strings.Contains(normalizedText, normalizedQuery):
		return weight + 25
	case fuzzyMatchQuery(query, text):
		return weight + 10
	default:
		return 0
	}
}

func collectTaskPathTitles(path []domain.TaskPathNode) string {
	if len(path) == 0 {
		return ""
	}
	parts := make([]string, 0, len(path))
	for _, node := range path {
		title := strings.TrimSpace(node.Title)
		if title != "" {
			parts = append(parts, title)
		}
	}
	return strings.Join(parts, " ")
}

func flattenSearchValue(raw any) []string {
	if raw == nil {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(value any) {
		switch v := value.(type) {
		case string:
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				out = append(out, trimmed)
			}
		case bool:
			out = append(out, fmt.Sprint(v))
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
			out = append(out, fmt.Sprint(v))
		case map[string]interface{}:
			for _, nested := range v {
				walk(nested)
			}
		case []interface{}:
			for _, nested := range v {
				walk(nested)
			}
		case []string:
			for _, nested := range v {
				walk(nested)
			}
		}
	}
	walk(raw)
	return out
}

func matchTokens(query, text string) bool {
	if strings.Contains(text, query) {
		return true
	}
	qTokens := splitTokens(query)
	if len(qTokens) == 0 {
		return true
	}
	tTokens := splitTokens(text)
	if len(tTokens) == 0 {
		return false
	}
	for _, q := range qTokens {
		matched := false
		for _, t := range tTokens {
			if tokenMatches(q, t) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func tokenMatches(queryToken, textToken string) bool {
	if queryToken == "" {
		return true
	}
	if strings.Contains(textToken, queryToken) {
		return true
	}
	if isSingleAdjacentTransposition(queryToken, textToken) {
		return true
	}
	maxDistance := len(queryToken) / 3
	if maxDistance < 1 {
		maxDistance = 1
	}
	if maxDistance > 3 {
		maxDistance = 3
	}
	distance := levenshteinDistance(queryToken, textToken, maxDistance)
	return distance >= 0 && distance <= maxDistance
}

func isSingleAdjacentTransposition(a, b string) bool {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) != len(br) || len(ar) < 2 {
		return false
	}

	i := 0
	for i < len(ar) && ar[i] == br[i] {
		i++
	}
	if i >= len(ar)-1 {
		return false
	}
	if ar[i] != br[i+1] || ar[i+1] != br[i] {
		return false
	}
	for j := i + 2; j < len(ar); j++ {
		if ar[j] != br[j] {
			return false
		}
	}
	return true
}

func normalizeSearchText(value string) string {
	if value == "" {
		return ""
	}
	lowered := strings.ToLower(value)
	var b strings.Builder
	b.Grow(len(lowered))
	lastSpace := false
	for _, r := range lowered {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			b.WriteRune(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func splitTokens(value string) []string {
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return nil
	}
	return parts
}

func swapKeyboardLayout(value string) string {
	if value == "" {
		return ""
	}
	mapping := keyboardSwapMap()
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		if mapped, ok := mapping[r]; ok {
			b.WriteRune(mapped)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func keyboardSwapMap() map[rune]rune {
	return map[rune]rune{
		'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't', 'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p', 'х': '[', 'ъ': ']',
		'ф': 'a', 'ы': 's', 'в': 'd', 'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k', 'д': 'l', 'ж': ';', 'э': '\'',
		'я': 'z', 'ч': 'x', 'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm', 'б': ',', 'ю': '.',
		'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T', 'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P', 'Х': '{', 'Ъ': '}',
		'Ф': 'A', 'Ы': 'S', 'В': 'D', 'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K', 'Д': 'L', 'Ж': ':', 'Э': '"',
		'Я': 'Z', 'Ч': 'X', 'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M', 'Б': '<', 'Ю': '>',
		'q': 'й', 'w': 'ц', 'e': 'у', 'r': 'к', 't': 'е', 'y': 'н', 'u': 'г', 'i': 'ш', 'o': 'щ', 'p': 'з', '[': 'х', ']': 'ъ',
		'a': 'ф', 's': 'ы', 'd': 'в', 'f': 'а', 'g': 'п', 'h': 'р', 'j': 'о', 'k': 'л', 'l': 'д', ';': 'ж', '\'': 'э',
		'z': 'я', 'x': 'ч', 'c': 'с', 'v': 'м', 'b': 'и', 'n': 'т', 'm': 'ь', ',': 'б', '.': 'ю',
		'Q': 'Й', 'W': 'Ц', 'E': 'У', 'R': 'К', 'T': 'Е', 'Y': 'Н', 'U': 'Г', 'I': 'Ш', 'O': 'Щ', 'P': 'З', '{': 'Х', '}': 'Ъ',
		'A': 'Ф', 'S': 'Ы', 'D': 'В', 'F': 'А', 'G': 'П', 'H': 'Р', 'J': 'О', 'K': 'Л', 'L': 'Д', ':': 'Ж', '"': 'Э',
		'Z': 'Я', 'X': 'Ч', 'C': 'С', 'V': 'М', 'B': 'И', 'N': 'Т', 'M': 'Ь', '<': 'Б', '>': 'Ю',
	}
}

func levenshteinDistance(a, b string, maxDistance int) int {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 {
		if len(br) <= maxDistance {
			return len(br)
		}
		return -1
	}
	if len(br) == 0 {
		if len(ar) <= maxDistance {
			return len(ar)
		}
		return -1
	}
	if abs(len(ar)-len(br)) > maxDistance {
		return -1
	}

	prev := make([]int, len(br)+1)
	curr := make([]int, len(br)+1)
	for j := 0; j <= len(br); j++ {
		prev[j] = j
	}

	for i := 1; i <= len(ar); i++ {
		curr[0] = i
		minRow := curr[0]
		for j := 1; j <= len(br); j++ {
			cost := 0
			if ar[i-1] != br[j-1] {
				cost = 1
			}
			ins := curr[j-1] + 1
			del := prev[j] + 1
			sub := prev[j-1] + cost
			curr[j] = minInt(ins, minInt(del, sub))
			if curr[j] < minRow {
				minRow = curr[j]
			}
		}
		if minRow > maxDistance {
			return -1
		}
		copy(prev, curr)
	}
	if prev[len(br)] > maxDistance {
		return -1
	}
	return prev[len(br)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
