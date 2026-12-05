"""Phase C expanded escape-safety corpus (held out from the rule design).
Per format: (a) a real file snippet that must never change, (b) the same snippet
collapsed onto one line with literal \\n (the model failure signature, repair
expected), (c) real single lines that contain an intentional backslash escape
(must never change). Plus hand-written adversarial cases."""
import glob, json, os, random, collections
random.seed(20261205)
G = lambda *ps: sorted({f for p in ps for f in glob.glob(p, recursive=True) if os.path.isfile(f) and 40 < os.path.getsize(f) < 30000})
SRC = {
 "python": (G("/usr/lib/python3.12/**/*.py"), ".py"),
 "go": (G("/usr/local/go1.24.7/src/**/*.go"), ".go"),
 "javascript": (G("/home/claude/.npm-global/lib/node_modules/**/*.js"), ".js"),
 "json": (G("/root/go/pkg/mod/**/*.json", "/home/claude/.npm-global/**/package.json"), ".json"),
 "yaml": (G("/usr/**/*.yaml", "/usr/**/*.yml", "/root/go/pkg/mod/**/*.yaml", "/root/go/pkg/mod/**/*.yml"), ".yaml"),
 "toml": (G("/root/go/pkg/mod/**/*.toml", "/usr/**/*.toml", "/home/claude/gorilla/**/*.toml"), ".toml"),
 "markdown": (G("/usr/**/*.md", "/root/go/pkg/mod/**/*.md", "/home/claude/.npm-global/**/*.md"), ".md"),
 "text": (G("/usr/share/doc/**/*.txt", "/usr/lib/python3.12/**/*.txt"), ".txt"),
}
cases = []
for lang, (files, ext) in SRC.items():
    random.shuffle(files)
    nfull = nline = 0
    for f in files:
        try: txt = open(f, encoding="utf-8").read()
        except Exception: continue
        if "\r" in txt or len(txt) < 40: continue
        snippet = "\n".join(txt.split("\n")[:25])
        if nfull < 60 and snippet.count("\n") >= 3:
            coll = snippet.replace("\n", "\\n")
            if "\\" not in snippet: coll = coll.replace("\t", "\\t")
            cases.append({"id": f"{lang}_fail_{nfull}", "category": lang + "_simulated_failure" + ("_with_backslashes" if "\\" in snippet else ""),
                          "path": "x" + ext, "content": coll, "should_repair": True, "intended": snippet, "source": f})
            cases.append({"id": f"{lang}_real_{nfull}", "category": lang + "_real_file", "path": "x" + ext, "content": snippet,
                          "should_repair": False, "intended": None, "source": f})
            nfull += 1
        for ln in txt.split("\n"):
            if nline >= 60: break
            if "\\" in ln and len(ln) < 200 and ln.strip():
                cases.append({"id": f"{lang}_line_{nline}", "category": lang + "_line_with_backslash", "path": "x" + ext,
                              "content": ln.strip(), "should_repair": False, "intended": None, "source": f})
                nline += 1
        if nfull >= 60 and nline >= 60: break
ADV = [  # (category, path, content) — all must be left unchanged
 ("regex", "x.py", r'PATTERN = re.compile(r"^(\d+)\n(\w+)\t$")'),
 ("regex", "x.js", r'const re = /\n+|\t|\\n/g;'),
 ("regex", "x.txt", r'^\s*\n\s*$'),
 ("regex", "x.go", r'var re = regexp.MustCompile(`\n\s+`)'),
 ("windows_path", "x.txt", r'C:\new\table\readme.txt'),
 ("windows_path", "x.py", r'path = "C:\\Users\\nina\\notes.txt"'),
 ("windows_path", "x.bat", r'copy C:\temp\new.txt D:\backup\new.txt'),
 ("windows_path", "x.md", r'Install to `C:\Program Files\tool\n1` (the folder is literally named n1).'),
 ("unicode", "x.md", "Café ☕ — 日本語のテキスト\\n is shown literally in this doc."),
 ("unicode", "x.py", 'msg = "Grüße\\nSchön"  # 🎉'),
 ("unicode", "x.txt", "emoji 🙂 then literal backslash-n: \\n"),
 ("comment", "x.go", r'// Split on "\n" and trim each field.'),
 ("comment", "x.py", r'# use "\n".join(lines) to rebuild the text'),
 ("comment", "x.js", r'/* the separator is \n, never \r\n */'),
 ("json_string", "x.json", r'{"msg": "line1\nline2", "path": "a\\b"}'),
 ("json_string", "x.json", r'{"template": "Hello,\n{{name}}\n"}'),
 ("yaml_escape", "x.yaml", r'message: "first line\nsecond line"'),
 ("toml_escape", "x.toml", r'greeting = "hello\nworld"'),
 ("markdown_code", "x.md", r'Use `printf("a\n")` to print a line.'),
 ("printf", "x.c", r'printf("%d\n", x);'),
 ("malformed", "x.py", "def f():\\n    return 1\n    # second real line"),
 ("malformed", "x.py", "def f():\\n    return \"a\\\\nb\"\\n"),
 ("malformed", "x.txt", "\\"),
 ("malformed", "x.txt", "trailing backslash \\"),
 ("malformed", "x.py", "x = 1\\n\\\\n"),
 ("shell", "x.sh", r'echo -e "a\nb" | sed "s/\t/ /g"'),
 ("latex", "x.tex", r'\newcommand{\R}{\mathbb{R}} \textbf{note} \\ \n'),
 ("csv", "x.csv", r'id,text\n1,"a\nb"'),
]
for i, (cat, p, c) in enumerate(ADV):
    cases.append({"id": f"adv_{cat}_{i}", "category": "adversarial_" + cat, "path": p, "content": c, "should_repair": False, "intended": None, "source": "handwritten"})
# Adversarial *positives*: genuine collapse in non-code formats (documents the intended scope)
POS = [("yaml", "x.yaml", "a: 1\nb:\n  - x\n  - y\n"), ("markdown", "x.md", "# Title\n\nSome text.\n\n- item\n"),
       ("unicode", "x.py", "def hi():\n    return 'héllo 🙂'\n")]
for i, (cat, p, intended) in enumerate(POS):
    cases.append({"id": f"pos_{cat}_{i}", "category": "adversarial_collapsed_" + cat, "path": p, "content": intended.replace("\n", "\\n"),
                  "should_repair": True, "intended": intended, "source": "handwritten"})
json.dump(cases, open("escape_expanded.json", "w"))
print(len(cases)); print(json.dumps(collections.Counter(c["category"] for c in cases), indent=0))
