import argparse,json,sys,os,tempfile,time
from pathlib import Path
from openai import OpenAI
sys.path.insert(0,"/root/baton")
from verifier import verify
# reuse agent_runner core via import? script runs main on import, so duplicate minimal loop using its functions is avoided by calling runner per task is not possible.
# This wrapper keeps LiteLLM as a drop-in OpenAI-compatible client via litellm.completion.
import litellm
ap=argparse.ArgumentParser(); ap.add_argument("--base-url",required=True); ap.add_argument("--model",required=True); ap.add_argument("--token",required=True); ap.add_argument("--manifest",required=True); ap.add_argument("--out",required=True); ap.add_argument("--condition",required=True); ap.add_argument("--limit",type=int,default=0); ap.add_argument("--offset",type=int,default=0); a=ap.parse_args()
# Use Q2 agent loop by importing after monkeypatching OpenAI completion? Simpler: invoke agent_runner for OpenAI-compatible proxy; LiteLLM proxy will be used instead.
print("use proxy",flush=True)
