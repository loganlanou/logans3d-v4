// Package slug builds the URL-safe names used in product and category links.
package slug

import "strings"

// Make converts a display name into a lowercase slug containing only letters,
// digits and single hyphens. Apostrophes are dropped ("Baby's" -> "babys");
// every other run of characters becomes one hyphen.
func Make(name string) string {
	var b strings.Builder
	pendingHyphen := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			if pendingHyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingHyphen = false
			b.WriteRune(r)
		case r == '\'' || r == '’' || r == '‘':
			// dropped without breaking the word
		default:
			pendingHyphen = true
		}
	}
	return b.String()
}
