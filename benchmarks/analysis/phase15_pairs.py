import json, math, os

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, 'reports', 'phase15')

def load(name):
    return json.load(open(os.path.join(ROOT, 'reports', 'phase15', name), encoding='utf-8'))

def by_task(d):
    return {r['task']: r for r in d['results']}

A = load('GPU_A_seed42.json'); F = load('GPU_F_seed42.json')
B = load('CONDITION_B_t0.json'); BR = load('CONDITION_B_REGEN.json')
EN = load('GPU_E_noregen.json'); ER = load('GPU_E_final2.json')
conds = {'A': A, 'F': F, 'B': B, 'B+regen': BR, 'E_noregen': EN, 'E': ER}
maps = {k: by_task(v) for k, v in conds.items()}
tasks = sorted(maps['A'])
cats = sorted({r['category'] for r in A['results']})

pairs = {}
for t in tasks:
    pairs[t] = {'category': maps['A'][t]['category']}
    for k in conds:
        pairs[t][k] = bool(maps[k][t]['success'])
    for k in ('A', 'E'):
        pairs[t][k + '_turns'] = maps[k][t]['turns']
        pairs[t][k + '_calls'] = maps[k][t]['tool_calls']

def pair_stats(x, y):
    shared = sum(1 for t in tasks if maps[x][t]['success'] and maps[y][t]['success'])
    x_only = [t for t in tasks if maps[x][t]['success'] and not maps[y][t]['success']]
    y_only = [t for t in tasks if maps[y][t]['success'] and not maps[x][t]['success']]
    fail = sum(1 for t in tasks if not maps[x][t]['success'] and not maps[y][t]['success'])
    n = len(x_only) + len(y_only)
    p = 2 * sum(math.comb(n, i) for i in range(0, min(len(x_only), len(y_only)) + 1)) / (2 ** n) if n else 1.0
    return {'shared_success': shared, 'x_only': x_only, 'y_only': y_only,
            'shared_failure': fail, 'mcnemar_exact_p': p}

category = []
for c in cats:
    ts = [t for t in tasks if pairs[t]['category'] == c]
    row = {'category': c, 'n': len(ts)}
    for k in conds:
        row[k] = sum(maps[k][t]['success'] for t in ts)
    category.append(row)

summary = {}
for k, d in conds.items():
    summary[k] = {x: d[x] for x in ('condition', 'tasks', 'success', 'turns', 'tool_calls',
                                    'protocol_errors', 'schema_errors', 'gateway_errors',
                                    'wall_seconds', 'gpu_seconds_per_success', 'tasks_per_gpu_hour',
                                    'mean_latency_ms') if x in d}
    if k == 'B+regen':
        summary[k]['recovery_attempts'] = sum(r.get('recovery_attempts', 0) for r in BR['results'])

result = {
    'conditions': summary,
    'pairs': pairs,
    'paired': {f'{a}_vs_{b}': pair_stats(a, b) for a, b in
               [('A', 'F'), ('A', 'B'), ('A', 'E_noregen'), ('A', 'E'), ('A', 'B+regen'), ('E_noregen', 'E')]},
    'by_category': category,
}
open(os.path.join(OUT, 'task_pairs.json'), 'w', encoding='utf-8', newline='\n').write(json.dumps(result, indent=2) + '\n')

md = ['# Task-Level Analysis', '',
      'Controlled run: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, seed 123, temperature 0,',
      'same 50 tasks. `A` native, `F` Baton native, `B` Baton-rendered prompt direct to',
      'vLLM completions with the upstream parser, `E_noregen` Baton raw with regeneration',
      'disabled, `E` full Baton raw. `B+regen` applies the same recovery instruction with',
      'the upstream parser. Raw artifacts: `task_pairs.json`, condition JSONs in this directory.', '',
      '## Condition matrix', '',
      '| Condition | Success | Turns | Calls | R4 attempts | Gateway errors | GPU-s/success |',
      '|---|---:|---:|---:|---:|---:|---:|']
for k in ('A', 'F', 'B', 'E_noregen', 'B+regen', 'E'):
    s = summary[k]
    md.append(f"| {k} | {s['success']}/{s['tasks']} | {s['turns']} | {s['tool_calls']} | "
              f"{s.get('recovery_attempts', '—')} | {s.get('gateway_errors', 0)} | "
              f"{s['gpu_seconds_per_success']:.2f} |")
md += ['', 'Paired outcomes (McNemar exact, same 50 tasks):', '',
       '| Pair | Shared success | First-only | Second-only | Shared failure | p |',
       '|---|---:|---:|---:|---:|---:|']
for k, v in result['paired'].items():
    md.append(f"| {k.replace('_vs_', ' vs ')} | {v['shared_success']} | {len(v['x_only'])} | "
              f"{len(v['y_only'])} | {v['shared_failure']} | {v['mcnemar_exact_p']:.5f} |")
md += ['', '## Category outcomes', '',
       '| Category | n | A | F | B | E_noregen | B+regen | E |',
       '|---|---:|---:|---:|---:|---:|---:|---:|']
for row in category:
    md.append(f"| {row['category']} | {row['n']} | {row['A']} | {row['F']} | {row['B']} | "
              f"{row['E_noregen']} | {row['B+regen']} | {row['E']} |")
md += ['', '## First divergence and attribution', '',
       '- A, F, B, and E_noregen all score **40/50**. All ten `addfn` tasks fail.',
       '- B and E_noregen both see the same malformed single-quoted tool call on turn 1.',
       '  B silently stops with content; E_noregen returns ten typed R5 errors and does not',
       '  execute an invalid call.',
       '- B+regen and E both append the same recovery instruction and retry before delivery.',
       '  B+regen succeeds 48/50; E succeeds 47/50. The difference is one recovery outcome,',
       '  not a parser success difference.',
       '- The seven extra successes are therefore **recovery-attributed**, not parser-,',
       '  validation-, rendering-, or generation-attributed.',
       '- The earlier Phase 1 conclusion "raw generation diverged" was an instrumentation',
       '  artifact: the non-stream path performed R4 but did not increment a recovery metric.',
       '  That metric is now fixed and the controlled experiment shows 10 R4 attempts.',
       '',
       'No A-only wins, no native-only wins. Native and raw parsers agree on the malformed',
       'input; recovery is the intervention that changes task outcomes.']
open(os.path.join(OUT, 'TASK_LEVEL_ANALYSIS.md'), 'w', encoding='utf-8', newline='\n').write('\n'.join(md) + '\n')
print(json.dumps({k: v['success'] for k, v in summary.items()}, indent=2))
