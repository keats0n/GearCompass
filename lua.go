package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Reader for WoW SavedVariables: only literals, nothing is executed.
type luaReader struct {
	s string
	i int
}

type table = map[string]any

func parseSaved(src string) (vars table, err error) {
	defer func() {
		if r := recover(); r != nil {
			vars, err = nil, fmt.Errorf("saved variables: %v", r)
		}
	}()
	src = strings.TrimPrefix(src, "\ufeff")
	r := &luaReader{s: src}
	vars = table{}
	for {
		r.ws()
		if r.i >= len(r.s) {
			return vars, nil
		}
		name := r.word()
		if name == "" {
			panic(fmt.Sprintf("name expected at %d", r.i))
		}
		r.expect('=')
		vars[name] = r.value(0)
	}
}

func (r *luaReader) ws() {
	for r.i < len(r.s) {
		c := r.s[r.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			r.i++
		} else if strings.HasPrefix(r.s[r.i:], "--") {
			n := strings.IndexByte(r.s[r.i:], '\n')
			if n < 0 {
				r.i = len(r.s)
			} else {
				r.i += n
			}
		} else {
			return
		}
	}
}

func (r *luaReader) peek() byte {
	r.ws()
	if r.i >= len(r.s) {
		panic("unexpected end")
	}
	return r.s[r.i]
}

func (r *luaReader) expect(c byte) {
	if r.peek() != c {
		panic(fmt.Sprintf("%q expected at %d", c, r.i))
	}
	r.i++
}

func (r *luaReader) word() string {
	r.ws()
	a := r.i
	for r.i < len(r.s) {
		c := r.s[r.i]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || r.i > a && c >= '0' && c <= '9' {
			r.i++
		} else {
			break
		}
	}
	return r.s[a:r.i]
}

func (r *luaReader) str() string {
	q := r.s[r.i]
	r.i++
	var b strings.Builder
	for {
		c := r.s[r.i]
		r.i++
		switch {
		case c == q:
			return b.String()
		case c != '\\':
			b.WriteByte(c)
		default:
			e := r.s[r.i]
			r.i++
			switch {
			case e == 'n':
				b.WriteByte('\n')
			case e == 'r':
				b.WriteByte('\r')
			case e == 't':
				b.WriteByte('\t')
			case e >= '0' && e <= '9':
				n := int(e - '0')
				for k := 0; k < 2 && r.s[r.i] >= '0' && r.s[r.i] <= '9'; k++ {
					n = n*10 + int(r.s[r.i]-'0')
					r.i++
				}
				b.WriteByte(byte(n))
			default:
				b.WriteByte(e)
			}
		}
	}
}

func (r *luaReader) value(depth int) any {
	if depth > 40 {
		panic("nested too deeply")
	}
	c := r.peek()
	switch {
	case c == '{':
		r.i++
		t := table{}
		n := 0
		for {
			switch c = r.peek(); {
			case c == '}':
				r.i++
				return t
			case c == ',' || c == ';':
				r.i++
			case c == '[':
				r.i++
				k := r.value(depth + 1)
				r.expect(']')
				r.expect('=')
				key := ""
				switch v := k.(type) {
				case string:
					key = v
				case float64:
					key = strconv.FormatFloat(v, 'f', -1, 64)
				default:
					panic("bad key")
				}
				t[key] = r.value(depth + 1)
			default:
				save := r.i
				if w := r.word(); w != "" && w != "true" && w != "false" && w != "nil" {
					r.expect('=')
					t[w] = r.value(depth + 1)
					continue
				}
				r.i = save
				n++
				t[strconv.Itoa(n)] = r.value(depth + 1)
			}
		}
	case c == '"' || c == '\'':
		return r.str()
	case c == '-' || c == '.' || c >= '0' && c <= '9':
		a := r.i
		for r.i < len(r.s) && strings.IndexByte("+-.0123456789eExXabcdfABCDF", r.s[r.i]) >= 0 {
			r.i++
		}
		f, err := strconv.ParseFloat(r.s[a:r.i], 64)
		if err != nil {
			panic(err)
		}
		return f
	}
	switch w := r.word(); w {
	case "true":
		return true
	case "false":
		return false
	case "nil":
		return nil
	default:
		panic(fmt.Sprintf("unexpected %q at %d", w, r.i))
	}
}

func luaQuote(s string) string {
	s = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\r", "").Replace(s)
	return "\"" + s + "\""
}

func num(v any) int {
	f, _ := v.(float64)
	return int(f)
}
func str(v any) string { s, _ := v.(string); return s }
func tab(v any) table  { t, _ := v.(table); return t }
