"""ACCEPTANCE held-out escape-safety corpus for the release candidate (R-5).
Generated and frozen (sha256 recorded) before the new rule was evaluated on it;
not inspected during rule design. Languages disjoint from every earlier corpus.
Generated and frozen BEFORE the rule change was written. File pools differ
from every earlier corpus (dev: hand-written; P1 held-out: python3.12 stdlib,
GOROOT, npm *.js; final-qualification: those plus JSON/YAML/TOML/Markdown/
text). Seed 20261206.
Classes: real 25-line snippet (must not change); the same snippet collapsed
with literal \\n (repair expected); real single lines containing a backslash
(must not change), with lines that mention an escape in a comment, docstring
or string sampled separately because they are the known risk."""
import glob, json, os, random, re, collections, hashlib, sys
random.seed(20261207)
def G(*ps):
    return sorted({f for p in ps for f in glob.glob(p, recursive=True) if os.path.isfile(f) and 40 < os.path.getsize(f) < 40000})
POOLS = {
 "perl": (G("/usr/share/perl/**/*.pm", "/usr/share/perl/**/*.pl", "/usr/lib/**/perl*/**/*.pm"), ".pm"),
 "lua": (G("/usr/**/*.lua"), ".lua"),
 "c_source": (G("/usr/**/*.c", "/root/go/pkg/mod/**/*.c"), ".c"),
 "cpp": (G("/usr/**/*.cpp", "/usr/**/*.cc", "/usr/**/*.hpp"), ".cpp"),
 "java": (G("/usr/**/*.java", "/root/go/pkg/mod/**/*.java"), ".java"),
 "sql": (G("/usr/**/*.sql", "/root/go/pkg/mod/**/*.sql"), ".sql"),
 "css": (G("/usr/**/*.css", "/home/claude/.npm-global/**/*.css"), ".css"),
 "html": (G("/usr/**/*.html", "/home/claude/.npm-global/**/*.html"), ".html"),
 "xml": (G("/usr/**/*.xml"), ".xml"),
 "ini_conf": (G("/usr/**/*.ini", "/etc/**/*.conf", "/usr/**/*.cfg"), ".conf"),
 "proto": (G("/root/go/pkg/mod/**/*.proto", "/usr/**/*.proto"), ".proto"),
 "cmake": (G("/usr/**/*.cmake"), ".cmake"),
}
POOLS_UNUSED = {
 "python": (G("/usr/lib/python3/dist-packages/**/*.py", "/usr/local/lib/python3.13/**/*.py"), ".py"),
 "go": (G("/root/go/pkg/mod/**/*.go"), ".go"),
 "typescript": (G("/home/claude/.npm-global/**/*.ts", "/home/claude/.npm-global/**/*.mts"), ".ts"),
 "js_module": (G("/home/claude/.npm-global/**/*.mjs", "/home/claude/.npm-global/**/*.cjs"), ".mjs"),
 "c_header": (G("/usr/include/**/*.h"), ".h"),
 "shell": (G("/usr/share/**/*.sh", "/etc/**/*.sh", "/usr/lib/**/*.sh"), ".sh"),
 "rst_doc": (G("/usr/lib/python3/dist-packages/**/*.rst", "/usr/share/doc/**/*.rst", "/root/go/pkg/mod/**/*.rst"), ".rst"),
}
MENTION = re.compile(r"(#|//|/\*|\*|--|\"\"\"|''').*\\[ntr]|\\[ntr].*(characters?|newline|escape|separator|line break)", re.I)
cases = []
for lang, (files, ext) in POOLS.items():
    random.shuffle(files)
    nfull = nline = nment = 0
    for f in files:
        try:
            txt = open(f, encoding="utf-8").read()
        except Exception:
            continue
        if "\r" in txt or len(txt) < 40:
            continue
        lines = txt.split("\n")
        if nfull < 60:
            start = random.randrange(0, max(1, len(lines) - 25))
            snippet = "\n".join(lines[start:start + 25])
            if snippet.count("\n") >= 3 and snippet.strip():
                coll = snippet.replace("\n", "\\n")
                cases.append({"id": f"{lang}_fail_{nfull}", "category": lang + "_collapsed" + ("_with_backslashes" if "\\" in snippet else ""),
                              "path": "x" + ext, "content": coll, "should_repair": True, "intended": snippet, "source": f})
                cases.append({"id": f"{lang}_real_{nfull}", "category": lang + "_real_file", "path": "x" + ext, "content": snippet,
                              "should_repair": False, "intended": None, "source": f})
                nfull += 1
        for ln in lines:
            s = ln.strip()
            if "\\" not in s or not s or len(s) > 220:
                continue
            if MENTION.search(s) and nment < 60:
                cases.append({"id": f"{lang}_mention_{nment}", "category": lang + "_line_mentioning_escape", "path": "x" + ext,
                              "content": s, "should_repair": False, "intended": None, "source": f})
                nment += 1
            elif nline < 60 and random.random() < 0.3:
                cases.append({"id": f"{lang}_line_{nline}", "category": lang + "_line_with_backslash", "path": "x" + ext,
                              "content": s, "should_repair": False, "intended": None, "source": f})
                nline += 1
        if nfull >= 60 and nline >= 60 and nment >= 60:
            break
out = sys.argv[1]
json.dump(cases, open(out, "w"))
print(len(cases), hashlib.sha256(open(out, "rb").read()).hexdigest())
print(json.dumps(collections.Counter(c["category"] for c in cases)))
