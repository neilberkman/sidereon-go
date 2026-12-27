package sidereon

import "strings"

// netrcEntry gives the login and password of the last entry for host in a netrc
// file, and says if there is one. A malformed file is not valid as a whole, because
// words at the wrong place can belong to another host: a word that is no keyword in
// the place of one, a missing value, a value stated twice in one entry, and a quote
// or a backslash at the end of a line.
func netrcEntry(text, host string) (login, password string, found, valid bool) {
	r := netrcReader{text: text}
	for word := r.keyword(); word != ""; {
		ofHost := false
		switch word {
		case "macdef":
			r.skipMacro()
			word = r.keyword()
			continue
		case "machine":
			ofHost = r.value() == host
		case "default":
		default:
			r.malformed = true
		}
		entry := map[string]string{}
		for word = r.keyword(); word == "login" || word == "user" || word == "password" || word == "account"; word = r.keyword() {
			if word == "user" {
				word = "login"
			}
			if _, twice := entry[word]; twice {
				r.malformed = true
			}
			entry[word] = r.value()
		}
		if ofHost {
			login, password, found = entry["login"], entry["password"], true
		}
	}
	if r.malformed {
		return "", "", false, false
	}
	return login, password, found, true
}

const netrcSpace = " \t\r\n"

type netrcReader struct {
	text      string
	malformed bool
}

// keyword gives the next word in the place of a keyword, where a comment can stand
// too. It is empty at the end and once the file is malformed.
func (r *netrcReader) keyword() string {
	r.text = strings.TrimLeft(r.text, netrcSpace)
	for strings.HasPrefix(r.text, "#") {
		_, r.text, _ = strings.Cut(r.text, "\n")
		r.text = strings.TrimLeft(r.text, netrcSpace)
	}
	if r.text == "" || r.malformed {
		return ""
	}
	word, _ := r.word()
	r.malformed = r.malformed || word == ""
	return word
}

// value gives the word behind a keyword. A keyword that begins an entry is no value
// without quotes.
func (r *netrcReader) value() string {
	r.text = strings.TrimLeft(r.text, netrcSpace)
	word, quoted := r.word()
	if !quoted && (word == "" || word == "machine" || word == "default" || word == "macdef") {
		r.malformed = true
	}
	return word
}

// word reads a word at the start of the text. In double quotes it can contain spaces,
// and a backslash stands before a character that is taken as it is.
func (r *netrcReader) word() (word string, quoted bool) {
	quoted = strings.HasPrefix(r.text, `"`)
	i := 0
	if quoted {
		i = 1
	}
	var out strings.Builder
	for ; i < len(r.text); i++ {
		c := r.text[i]
		if quoted && c == '"' {
			r.text = r.text[i+1:]
			return out.String(), true
		}
		if !quoted && strings.IndexByte(netrcSpace, c) >= 0 {
			break
		}
		if c == '\\' {
			if i++; i == len(r.text) {
				r.malformed = true
				break
			}
			c = r.text[i]
		}
		if c == '\r' || c == '\n' {
			r.malformed = true
			break
		}
		out.WriteByte(c)
	}
	r.malformed = r.malformed || quoted
	r.text = r.text[i:]
	return out.String(), quoted
}

// skipMacro skips a macro, which ends with an empty line.
func (r *netrcReader) skipMacro() {
	_, r.text, _ = strings.Cut(strings.ReplaceAll(r.text, "\r\n", "\n"), "\n\n")
}
