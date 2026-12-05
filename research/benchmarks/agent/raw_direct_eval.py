#!/usr/bin/env python3
"""Condition B: direct vLLM raw completions with Baton-rendered prompts.

No Baton gateway is in the request path. The same 50 tasks, prompts, tools,
sampling, and verifiers are used. Tool calls are parsed with the pinned upstream
vLLM Hermes parser so this isolates generation from gateway parsing/validation.
"""
import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(ROOT, 'benchmarks', 'differential'))
import gpu_agent_eval as agent  # noqa: E402
import run_differential as rd  # noqa: E402

VLLM_ROOT = os.environ.get('VLLM_ROOT', '/workspace/venv/lib/python3.12/site-packages')
parser_cls, upstream_path = rd._install_stubs(VLLM_ROOT)


class CharTokenizer:
    def encode(self, text, add_special_tokens=False):
        return [ord(c) for c in text]

    def decode(self, ids, **kwargs):
        return ''.join(chr(i) for i in ids)


def post(url, body, stream=False):
    req = urllib.request.Request(url.rstrip('/') + '/completions',
                                 data=json.dumps(body).encode(),
                                 headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(req, timeout=300) as r:
        if not stream:
            return json.loads(r.read())
        text = []
        usage = {}
        finish = None
        while True:
            line = r.readline()
            if not line:
                break
            line = line.strip()
            if not line.startswith(b'data: '):
                continue
            payload = line[6:]
            if payload == b'[DONE]':
                break
            try:
                obj = json.loads(payload)
            except Exception:
                continue
            if obj.get('usage'):
                usage = obj['usage']
            for ch in obj.get('choices', []):
                if ch.get('text'):
                    text.append(ch['text'])
                if ch.get('finish_reason'):
                    finish = ch['finish_reason']
        return {'choices': [{'text': ''.join(text), 'finish_reason': finish}], 'usage': usage}


def render(batonctl, profiles, model, messages, tools, temperature, max_tokens):
    req = {
        'model': model, 'messages': messages, 'tools': tools,
        'tool_choice': 'auto', 'temperature': temperature, 'max_tokens': max_tokens,
    }
    with tempfile.NamedTemporaryFile('w', suffix='.json', delete=False, encoding='utf-8') as f:
        json.dump(req, f)
        path = f.name
    try:
        p = subprocess.run([batonctl, 'render', '-profiles', profiles, '-model', model,
                            '-request', path], capture_output=True, text=True, timeout=60)
        if p.returncode != 0:
            raise RuntimeError('render failed: ' + p.stderr[:500])
        return p.stdout
    finally:
        os.unlink(path)


def run_task(task, args, workroot):
    d = os.path.join(workroot, task['id'])
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d, exist_ok=True)
    task['setup'](d)
    messages = [{'role': 'system', 'content': agent.SYSTEM},
                {'role': 'user', 'content': task['prompt']}]
    st = {'task': task['id'], 'category': task['category'], 'success': False, 'turns': 0,
          'tool_calls': 0, 'protocol_errors': [], 'gateway_errors': [], 'schema_errors': [],
          'latency_ms': [], 'prompt_tokens': 0, 'completion_tokens': 0, 'finish_reasons': [],
          'transcript': []}
    for turn in range(args.max_turns):
        st['turns'] += 1
        calls = []
        info = None
        for regen in range(2):
            prompt = render(args.batonctl, args.profiles, args.model, messages, agent.TOOLS,
                            args.temperature, args.max_tokens)
            t0 = time.time()
            try:
                body = {'model': args.model, 'prompt': prompt,
                        'temperature': args.temperature, 'max_tokens': args.max_tokens,
                        'stream': args.stream}
                if args.seed is not None:
                    body['seed'] = args.seed
                resp = post(args.base_url, body, stream=args.stream)
            except Exception as e:
                st['gateway_errors'].append({'message': str(e)})
                break
            st['latency_ms'].append(int((time.time() - t0) * 1000))
            choice = resp['choices'][0]
            text = choice.get('text') or ''
            if resp.get('usage'):
                st['prompt_tokens'] += resp['usage'].get('prompt_tokens', 0)
                st['completion_tokens'] += resp['usage'].get('completion_tokens', 0)
            st['finish_reasons'].append(choice.get('finish_reason'))
            parser = parser_cls(tokenizer=CharTokenizer())
            info = parser.extract_tool_calls(text, None)
            calls = []
            for i, c in enumerate(info.tool_calls or []):
                calls.append({'id': f'call_b_{turn}_{i}', 'type': 'function',
                              'function': {'name': c.function.name,
                                           'arguments': c.function.arguments}})
            st['transcript'].append({'turn': turn, 'regen': regen, 'prompt_len': len(prompt),
                                     'prompt': prompt, 'raw_text': text[:4000],
                                     'parser_called': bool(info.tools_called),
                                     'calls': calls})
            if calls:
                break
            if regen == 0 and args.regen and '<tool_call>' in text:
                st['recovery_attempts'] = st.get('recovery_attempts', 0) + 1
                messages.append({'role': 'user', 'content':
                                 'Your previous response did not contain a valid tool call. Respond with exactly one or more <tool_call>{"name": ..., "arguments": ...}</tool_call> blocks and no other text.'})
                continue
            messages.append({'role': 'assistant', 'content': info.content or text})
            break
        if not calls:
            break
        st['tool_calls'] += len(calls)
        messages.append({'role': 'assistant', 'content': info.content or None, 'tool_calls': calls})
        for call in calls:
            name = call['function']['name']
            raw = call['function']['arguments']
            try:
                targs = json.loads(raw)
            except Exception:
                st['protocol_errors'].append({'tool': name, 'error': 'invalid JSON arguments'})
                messages.append({'role': 'tool', 'tool_call_id': call['id'],
                                 'content': 'ERROR: invalid JSON arguments'})
                continue
            if not isinstance(targs, dict):
                st['protocol_errors'].append({'tool': name, 'error': 'not an object'})
                messages.append({'role': 'tool', 'tool_call_id': call['id'],
                                 'content': 'ERROR: arguments must be an object'})
                continue
            if name not in {t['function']['name'] for t in agent.TOOLS}:
                st['protocol_errors'].append({'tool': name, 'error': 'unknown tool'})
                messages.append({'role': 'tool', 'tool_call_id': call['id'],
                                 'content': 'ERROR: unknown tool'})
                continue
            result = agent.exec_tool(d, name, targs)
            messages.append({'role': 'tool', 'tool_call_id': call['id'], 'content': result})
    try:
        st['success'] = bool(task['verify'](d))
    except Exception as e:
        st['verify_error'] = str(e)
    return st


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--base-url', required=True, help='vLLM root, e.g. http://127.0.0.1:8000/v1')
    ap.add_argument('--model', default='qwen2.5-7b-instruct-awq')
    ap.add_argument('--batonctl', default='/tmp/batonctl')
    ap.add_argument('--profiles', default='/workspace/baton/profiles/models')
    ap.add_argument('--max-turns', type=int, default=4)
    ap.add_argument('--max-tokens', type=int, default=300)
    ap.add_argument('--tasks', type=int, default=50)
    ap.add_argument('--out', required=True)
    ap.add_argument('--stream', action='store_true')
    ap.add_argument('--seed', type=int, default=None)
    ap.add_argument('--temperature', type=float, default=0.1)
    ap.add_argument('--regen', action='store_true')
    ap.add_argument('--task-source', default='dev', choices=['dev', 'sealed'])
    args = ap.parse_args()

    if args.task_source == 'sealed':
        import sealed_tasks
        tasks = sealed_tasks.make_tasks()
    else:
        tasks = agent.make_tasks()
    tasks = tasks[: args.tasks]
    workroot = os.path.join(ROOT, 'tests', 'live', 'gpu-work', 'B')
    os.makedirs(workroot, exist_ok=True)
    results = []
    t0 = time.time()
    for task in tasks:
        st = run_task(task, args, workroot)
        print(json.dumps({k: st[k] for k in ('task', 'category', 'success', 'turns', 'tool_calls')}),
              flush=True)
        results.append(st)
    elapsed = time.time() - t0
    ok = sum(1 for r in results if r['success'])
    summary = {
        'condition': 'B_raw_direct', 'base_url': args.base_url, 'model': args.model,
        'tasks': len(results), 'success': ok, 'success_rate': ok / len(results) if results else 0,
        'turns': sum(r['turns'] for r in results),
        'tool_calls': sum(r['tool_calls'] for r in results),
        'protocol_errors': sum(len(r['protocol_errors']) for r in results),
        'gateway_errors': sum(len(r['gateway_errors']) for r in results),
        'schema_errors': sum(len(r['schema_errors']) for r in results),
        'prompt_tokens': sum(r['prompt_tokens'] for r in results),
        'completion_tokens': sum(r['completion_tokens'] for r in results),
        'wall_seconds': elapsed, 'gpu_seconds': elapsed,
        'gpu_seconds_per_success': (elapsed / ok) if ok else None,
        'tasks_per_gpu_hour': (ok / (elapsed / 3600)) if elapsed else 0,
        'mean_latency_ms': (sum(sum(r['latency_ms']) for r in results) /
                            max(1, sum(len(r['latency_ms']) for r in results))),
        'upstream_parser': upstream_path,
        'results': results,
        'note': 'Direct raw completions; no Baton gateway. Parsed with the pinned upstream Hermes parser.',
    }
    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    open(args.out, 'w', encoding='utf-8').write(json.dumps(summary, indent=2) + '\n')
    print(json.dumps({k: v for k, v in summary.items() if k != 'results'}, indent=2))


if __name__ == '__main__':
    main()
