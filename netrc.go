package sidereon

import "strings"

// netrcEntry gives the login and password of the last entry for host in a netrc
// file, and says if there is one. The file is not valid if it has a word that is
// no keyword in the place of one, or if a value is missing before the next entry:
// the words that follow could belong to another host.
func netrcEntry(text, host string) (login, password string, found, valid bool) {
	words := netrcWords{text: text}
	word, _ := words.next()
	for word != "" {
		ofHost := false
		switch {
		case word[0] == '#':
			words.skipLine()
			word, _ = words.next()
			continue
		case word == "macdef":
			words.skipMacro()
			word, _ = words.next()
			continue
		case word == "machine":
			name, plain := words.next()
			if name == "" || plain && netrcEndsEntry(name) {
				return "", "", false, false
			}
			ofHost = name == host
		case word != "default":
			return "", "", false, false
		}
		if ofHost {
			login, password, found = "", "", true
		}
		for word, _ = words.next(); word != "" && !netrcEndsEntry(word); word, _ = words.next() {
			if word[0] == '#' {
				words.skipLine()
				continue
			}
			value, plain := words.next()
			if plain && netrcEndsEntry(value) {
				return "", "", false, false
			}
			switch word {
			case "login", "user":
				if ofHost {
					login = value
				}
			case "password":
				if ofHost {
					password = value
				}
			case "account":
			default:
				return "", "", false, false
			}
		}
	}
	return login, password, found, true
}

func netrcEndsEntry(word string) bool {
	return word == "machine" || word == "default" || word == "macdef"
}

const netrcSpace = " \t\r\n"

// netrcWords splits the text of a netrc file into words. A word in double quotes
// can contain spaces, and a backslash stands before a character that is taken as
// it is.
type netrcWords struct{ text string }

// next gives the next word, empty at the end, and whether it is without quotes.
func (w *netrcWords) next() (word string, plain bool) {
	w.text = strings.TrimLeft(w.text, netrcSpace)
	end := netrcSpace
	if strings.HasPrefix(w.text, `"`) {
		w.text, end = w.text[1:], `"`
	}
	var out strings.Builder
	i := 0
	for ; i < len(w.text) && !strings.Contains(end, w.text[i:i+1]); i++ {
		if w.text[i] == '\\' {
			if i++; i == len(w.text) {
				break
			}
		}
		out.WriteByte(w.text[i])
	}
	if end == `"` && i < len(w.text) {
		i++
	}
	w.text = w.text[i:]
	return out.String(), end != `"`
}

func (w *netrcWords) skipLine() {
	_, w.text, _ = strings.Cut(w.text, "\n")
}

// skipMacro skips a macro, which ends with an empty line.
func (w *netrcWords) skipMacro() {
	_, w.text, _ = strings.Cut(strings.ReplaceAll(w.text, "\r\n", "\n"), "\n\n")
}
