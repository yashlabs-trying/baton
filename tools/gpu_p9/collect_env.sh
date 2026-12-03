#!/usr/bin/env bash
cd /root/baton
python3 -c 'import vllm,torch,transformers;print("vllm",vllm.__version__);print("torch",torch.__version__);print("transformers",transformers.__version__)'
nvidia-smi --query-gpu=name,memory.total,driver_version --format=csv,noheader
echo -n "cmdline: "; pid=$(pgrep -f "vllm serve" | head -1); tr '\0' ' ' < /proc/$pid/cmdline; echo
