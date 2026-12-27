package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var foldTitle = strings.NewReplacer("å", "a", "ä", "a", "á", "a", "à", "a", "â", "a", "ã", "a", "ö", "o", "ø", "o", "ô", "o", "ó", "o", "ò", "o", "é", "e", "è", "e", "ë", "e", "ê", "e", "í", "i", "ì", "i", "ï", "i", "ü", "u", "ú", "u", "ñ", "n", "ç", "c", "æ", "ae", "ß", "ss", "'", "", "’", "", "&", " and ")

func wordsOf(s string) []string {
	s = strings.TrimSpace(s)
	if len(s) > 2 && s[0] >= '1' && s[0] <= '9' && strings.HasPrefix(s[1:], ". ") {
		s = s[3:]
	}
	words := strings.Fields(searchTerms(foldTitle.Replace(strings.ToLower(s))))
	for i, w := range words {
		switch w {
		case "4k", "uhd", "2160":
			words[i] = "2160p"
		case "1080", "fullhd":
			words[i] = "1080p"
		case "720":
			words[i] = "720p"
		}
	}
	return words
}

// Bounded edit distance, allowing adjacent transpositions.
func nearWord(a, b string) bool {
	n := utf8.RuneCountInString(a)
	if n < 4 || n > 40 || strings.IndexFunc(a, unicode.IsDigit) >= 0 {
		return false
	}
	limit := 1
	if n >= 8 {
		limit = 2
	}
	m := utf8.RuneCountInString(b)
	if m < n-limit || m > n+limit || strings.IndexFunc(b, unicode.IsDigit) >= 0 {
		return false
	}
	x, y := []rune(a), []rune(b)
	var rows [3][43]int
	for j := 0; j <= m; j++ {
		rows[0][j] = j
	}
	for i := 1; i <= n; i++ {
		cur, prev := &rows[i%3], &rows[(i-1)%3]
		cur[0] = i
		best := i
		for j := 1; j <= m; j++ {
			cost := 0
			if x[i-1] != y[j-1] {
				cost = 1
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				cur[j] = min(cur[j], rows[(i-2)%3][j-2]+1)
			}
			best = min(best, cur[j])
		}
		if best > limit {
			return false
		}
	}
	return rows[n%3][m] <= limit
}

func relevance(query []string, title string) int {
	words := wordsOf(title)
	if len(query) == 0 || len(words) == 0 {
		return 0
	}
	flat := strings.Join(words, "")
	phrase := strings.Join(query, "")
	if utf8.RuneCountInString(phrase) >= 3 && strings.Contains(flat, phrase) {
		if strings.HasPrefix(flat, phrase) {
			return 110
		}
		return 100
	}
	score, matched, needed := 0, 0, 0
	textWords, matchedText := 0, 0
	for _, q := range query {
		weight := 1
		if len(query) > 1 {
			switch q {
			case "a", "an", "the", "and", "is", "are", "there", "of", "in", "on", "en", "ett", "och", "i", "film", "movie", "tv", "serie", "search", "please":
				weight = 0
			}
		}
		needed += weight
		isText := weight == 1 && strings.IndexFunc(q, unicode.IsDigit) < 0
		if isText {
			textWords++
		}
		best := 0
		for _, w := range words {
			if w == q {
				best = 95
				break
			}
			if utf8.RuneCountInString(q) >= 3 && strings.Contains(w, q) {
				best = 80
			}
			if weight != 0 && best < 65 && nearWord(q, w) {
				best = 65
			}
		}
		if best == 0 && utf8.RuneCountInString(q) >= 4 && strings.Contains(flat, q) {
			best = 75
		}
		if best == 0 && strings.IndexFunc(q, unicode.IsDigit) >= 0 {
			return 0
		}
		if best > 0 {
			matched += weight
			if isText {
				matchedText++
			}
		}
		score += best
	}
	if textWords > 0 && matchedText == 0 || matched*2 < needed || needed == 0 && score < 65*len(query) {
		return 0
	}
	return score / len(query)
}

func noHits() string {
	sources, errors, count := 0, 0, 0
	for _, f := range d.Feeds {
		if f.Paused {
			continue
		}
		sources++
		if f.Error != "" {
			errors++
			continue
		}
		count += len(movieLists(f))
	}
	switch {
	case sources == 0:
		return "Inga aktiva RSS-flöden. Kontrollera RSS-flöden i Sund."
	case errors > 0:
		return "Ingen träff i tillgängliga flöden. Minst ett RSS-flöde har ett fel. Kontrollera RSS-flöden i Sund."
	case count == 0:
		return "Inga sökbara RSS-poster ännu. Uppdatera flödena i Sund."
	default:
		return "Ingen träff i sparade RSS-poster. Prova ett annat ord i titeln."
	}
}
