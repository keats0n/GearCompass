"""Reads tables out of Lua source as plain text. Nothing is run: only literals are understood
(tables, strings, numbers, true/false/nil), anything else is an error."""
import re

TOKEN = re.compile(r"""\s+|--\[\[.*?\]\]|--[^\n]*|(?P<num>-?(?:0x[0-9a-fA-F]+|\d+\.?\d*(?:[eE][-+]?\d+)?|\.\d+))|(?P<name>[A-Za-z_]\w*)|(?P<str>"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(?P<sym>[{}\[\]=,;])""", re.S)
ESC = {"n": "\n", "t": "\t", "r": "\r", '"': '"', "'": "'", "\\": "\\", "\n": "\n"}


def unquote(s):
    raw = re.sub(rb"\\(\d{1,3}|.)", lambda m: bytes([int(m[1])]) if m[1].isdigit() else ESC.get(m[1].decode("latin1"), m[1].decode("latin1")).encode(), s[1:-1].encode(), flags=re.S)
    return raw.decode("utf-8", "replace")


class Reader:
    def __init__(self, text, at):
        self.text, self.at = text, at
        self.next()

    def next(self):
        while True:
            m = TOKEN.match(self.text, self.at)
            if not m:
                raise ValueError(f"not a literal at {self.at}: {self.text[self.at:self.at + 40]!r}")
            self.at = m.end()
            if m.lastgroup:
                self.kind, self.val = m.lastgroup, m[m.lastgroup]
                return

    def value(self):
        k, v = self.kind, self.val
        if k == "sym" and v == "{":
            return self.table()
        self.next()
        if k == "str":
            return unquote(v)
        if k == "num":
            return int(v, 16) if "x" in v else float(v) if re.search(r"[.eE]", v) else int(v)
        if k == "name" and v in ("true", "false", "nil"):
            return {"true": True, "false": False, "nil": None}[v]
        raise ValueError(f"not a literal: {v}")

    def table(self):
        out, n, plain = {}, 0, True
        self.next()
        while not (self.kind == "sym" and self.val == "}"):
            if self.kind == "sym" and self.val == "[":
                self.next()
                key = self.value()
                self.next(), self.next()  # ] =
                out[key] = self.value()
                plain = False
            else:
                save = (self.at, self.kind, self.val)
                if self.kind == "name" and self.val not in ("true", "false", "nil"):
                    key = self.val
                    self.next()
                    if self.val != "=":
                        raise ValueError(f"not a literal: {save[2]}")
                    self.next()
                    out[key] = self.value()
                    plain = False
                else:
                    n += 1
                    out[n] = self.value()
            if self.kind == "sym" and self.val in ",;":
                self.next()
        if self.at < len(self.text):
            try:
                self.next()
            except ValueError:
                self.kind, self.val = "end", ""
        return [out[i] for i in range(1, n + 1)] if plain else out


def tables(path, prefix):
    """Every `prefix... = { ... }` in a file: {what stands behind the prefix: the table}."""
    text, out = open(path, encoding="utf-8").read(), {}
    for m in re.finditer(r"^" + re.escape(prefix) + r"(\[[^\]]*\])?\s*=\s*(?=\{)", text, re.M):
        key = m[1][1:-1].strip('"') if m[1] else ""
        r = Reader(text, m.end())
        out[int(key) if key.isdigit() else key] = r.value()
    return out
