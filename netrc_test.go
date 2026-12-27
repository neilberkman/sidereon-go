package sidereon

import "testing"

func TestNetrcEntry(t *testing.T) {
	for _, test := range []struct {
		name, text, login, password string
		found, valid                bool
	}{
		{"a missing password at the end of the entry", "machine urs.earthdata.nasa.gov login bob\nmachine other login o password p\n", "bob", "", true, true},
		{"a password without a value before another host", "machine urs.earthdata.nasa.gov login bob password\nmachine other login o password secretp\n", "", "", false, false},
		{"a login without a value before the default entry", "machine urs.earthdata.nasa.gov password p login\ndefault login o password secretp\n", "", "", false, false},
		{"a password without a value at the end", "machine urs.earthdata.nasa.gov login bob password\n", "", "", false, false},
		{"a commented entry before", "# machine urs.earthdata.nasa.gov login old password oldpw\nmachine urs.earthdata.nasa.gov login bob password new\n", "bob", "new", true, true},
		{"a commented entry after", "machine urs.earthdata.nasa.gov login bob password new\n#machine urs.earthdata.nasa.gov login old password oldpw\n", "bob", "new", true, true},
		{"a commented entry behind an empty line", "machine urs.earthdata.nasa.gov login bob password new\n\n# machine urs.earthdata.nasa.gov login old password oldpw\n", "bob", "new", true, true},
		{"a comment behind an entry", "machine urs.earthdata.nasa.gov # the archive\n login bob # me\n password new\n", "bob", "new", true, true},
		{"two entries", "machine urs.earthdata.nasa.gov login a password b\nmachine urs.earthdata.nasa.gov login c password d\n", "c", "d", true, true},
		{"a password in quotes", "machine urs.earthdata.nasa.gov login bob password \"a b\"\n", "bob", "a b", true, true},
		{"a password that is a keyword in quotes", "machine urs.earthdata.nasa.gov login bob password \"machine\"\n", "bob", "machine", true, true},
		{"a backslash", "machine urs.earthdata.nasa.gov login bob password a\\b\n", "bob", "ab", true, true},
		{"a quote in a word", "machine urs.earthdata.nasa.gov login bob password \\\"a\"b\r\n", "bob", "\"a\"b", true, true},
		{"a quote that is not closed", "machine urs.earthdata.nasa.gov login bob password \"abc\nmachine other login o password secretp\n", "", "", false, false},
		{"a quote that is closed on another line", "machine urs.earthdata.nasa.gov login bob password \"abc\nmachine other login o password \"secretp\n", "", "", false, false},
		{"a commented machine line of another host", "machine urs.earthdata.nasa.gov\nlogin bob\npassword b\n#machine other\nlogin o\npassword secretp\n", "", "", false, false},
		{"a user beside a login", "machine urs.earthdata.nasa.gov login bob user o password secretp\n", "", "", false, false},
		{"a backslash at the end of a line", "machine urs.earthdata.nasa.gov login bob password abc\\\ndefault login o password secretp\n", "", "", false, false},
		{"a backslash at the end of the file", "machine urs.earthdata.nasa.gov login bob password abc\\", "", "", false, false},
		{"a comment with a backslash at its end", "machine urs.earthdata.nasa.gov login bob password b #dir\\\nmachine other\nlogin o password secretp\n", "bob", "b", true, true},
		{"empty quotes in the place of a keyword", "\"\" machine urs.earthdata.nasa.gov login bob password b\n", "", "", false, false},
		{"a macro", "macdef init\nmachine urs.earthdata.nasa.gov login m password m\n\nmachine urs.earthdata.nasa.gov login bob password new\n", "bob", "new", true, true},
		{"user and account", "machine urs.earthdata.nasa.gov user bob account x password new\n", "bob", "new", true, true},
		{"an unknown word", "machine urs.earthdata.nasa.gov login bob password a b\n", "", "", false, false},
		{"another host only", "machine other login o password p\ndefault login d password d\n", "", "", false, true},
		{"nothing", "", "", "", false, true},
	} {
		login, password, found, valid := netrcEntry(test.text, earthdataLoginHost)
		if login != test.login || password != test.password || found != test.found || valid != test.valid {
			t.Errorf("%s: %q %q %v %v", test.name, login, password, found, valid)
		}
	}
}
