#!/usr/bin/env python3
"""Deterministic causal replay of captured native malformed outputs.

Conditions C/D: feed the same captured assistant content to the upstream vLLM
Hermes parser and to Baton's parser. This does not run inference and does not
apply any repair.

The restricted-literal analysis uses ast.literal_eval only as an offline research
probe. Baton does not use eval or execute model text.
"""
import ast
import json
import os
import subprocess
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DEBUG = os.path.join(ROOT, 'reports', 'phase1', 'debug_A_addfn.json')
OUT = os.path.join(ROOT, 'reports', 'phase15', 'CAUSAL_REPLAY.json')

# Reuse the differential stubs.
sys.path.insert(0, os.path.join(ROOT, 'benchmarks', 'differential'))
import run_differential as rd  # noqa: E402

VLLM = os.environ.get('VLLM_ROOT', os.path.expanduser('~/vllm'))
BATONCTL = os.environ.get('BATONCTL', '/tmp/batonctl')
parser_cls, upstream_path = rd._install_stubs(VLLM)


def baton_parse(raw):
    with tempfile.NamedTemporaryFile('w', suffix='.jsonl', delete=False, encoding='utf-8') as f:
        f.write(json.dumps({'id': 'x', 'kind': 'valid', 'raw': raw}) + '\n')
        path = f.name
    try:
        p = subprocess.run([BATONCTL, 'parse', '-fixtures', path, '-chunk', '0'],
                           capture_output=True, text=True, timeout=30)
        if p.returncode != 0:
            return {'error': p.stderr.strip()[:500]}
        rec = json.loads(p.stdout.strip().splitlines()[0])
        return rec
    finally:
        os.unlink(path)


def main():
    d = json.load(open(DEBUG, encoding='utf-8'))
    rows = []
    for task in d['results']:
        for turn in task['transcript']:
            content = turn.get('content') or ''
            if '<tool_call>' not in content:
                continue
            # The upstream parser is asked to parse the captured assistant text.
            _, upstream_calls, upstream_err = rd.run_upstream(parser_cls, content, 0)
            baton = baton_parse(content)
            inner = content.split('<tool_call>', 1)[1].split('</tool_call>', 1)[0].strip()
            literal_ok = False
            literal = None
            try:
                literal = ast.literal_eval(inner)
                literal_ok = isinstance(literal, dict) and isinstance(literal.get('name'), str)
            except Exception:
                pass
            rows.append({
                'task': task['task'],
                'success_native': task['success'],
                'turn': turn['turn'],
                'native_calls': turn['tool_calls'],
                'upstream_parser_calls': len(upstream_calls),
                'upstream_parser_complete': bool(upstream_calls) and all(c['complete'] for c in upstream_calls),
                'upstream_parser_error': upstream_err,
                'baton_parser_calls': len(baton.get('calls', [])),
                'baton_parser_complete': bool(baton.get('calls')) and all(c.get('complete') for c in baton.get('calls', [])),
                'baton_parser_errors': baton.get('errors'),
                'baton_parse_error_codes': [c.get('error_code') for c in baton.get('calls', [])],
                'restricted_literal_ok': literal_ok,
                'restricted_literal_name': literal.get('name') if literal_ok else None,
                'restricted_has_content': bool(literal_ok and 'content' in (literal.get('arguments') or {})),
            })
    summary = {
        'source': DEBUG,
        'upstream_parser': upstream_path,
        'captured_cases': len(rows),
        'upstream_complete_calls': sum(r['upstream_parser_complete'] for r in rows),
        'baton_complete_calls': sum(r['baton_parser_complete'] for r in rows),
        'restricted_literal_ok': sum(r['restricted_literal_ok'] for r in rows),
        'note': 'ast.literal_eval is an offline research probe only; production never evals model text.',
        'rows': rows,
    }
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    open(OUT, 'w', encoding='utf-8', newline='\n').write(json.dumps(summary, indent=2) + '\n')
    print(json.dumps({k: v for k, v in summary.items() if k != 'rows'}, indent=2))


if __name__ == '__main__':
    main()
